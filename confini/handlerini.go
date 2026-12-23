package confini

import (
	"errors"
	"fmt"
	"io/fs"
	"iter"
	"os"
	"sync"

	"github.com/cardok/golib/files"
)

//
//-----------------------------------------------------------------[ HANDLER ]--

// Configer defines the client interface for [Handler].
type Configer interface {
	File() string
}

// Handler defines a simple ini config load/saver.
type Handler[T Configer] struct {
	file     string // File location.
	dispName string // Logger display prefix
}

// Init will create a config loader and its file if missing.
// Returns true if load is needed.
func (h *Handler[T]) Init(dispName, file string, defData []byte, dirMode fs.FileMode) (bool, error) {
	if h.file != "" { // Init already done.
		return false, nil
	}

	e := CreateOrUpgradeFile(file, defData, dirMode) // Create file if needed.
	if e != nil {
		return false, e
	}

	*h = *NewHandler[T](dispName, file) // Create our user settings
	return true, nil
}

// NewHandler creates a self loading struct [Handler].
// Self [Handler.Init] should be preferred as a loading method to init files.
// Use [NewHandler] only for concatenated config parts.
func NewHandler[T Configer](dispName, file string) *Handler[T] {
	return &Handler[T]{file: file, dispName: dispName}
}

// Load loads the ini config data.
func (cs *Handler[T]) Load(obj *T, fieldKey FieldMatching) error {
	sav := *cs
	ptr := obj

	cfg, e := OpenFile(cs.File())
	if e != nil {
		return e
	}
	errs := cfg.Unmarshal(&ptr, fieldKey)
	*obj = *ptr // Force ptr value as object is recreated.
	*cs = sav   // Force value of handler as it's set to blank by unmarshal.

	return errors.Join(errs...)
}

// File returns the config file path.
func (cs Handler[T]) File() string {
	return cs.file
}

// DispName returns the log prefix to use.
func (cs Handler[T]) DispName() string {
	return cs.dispName
}

//--------------------------------------------------[ ITEM / SLICE <--> DISK ]--

// LoadOne reads an INI file where a section represents an instance of struct T.
// The toGroup callback assigns the INI section header (group name) to the unmarshaled struct.
func LoadOne[T any](path string, matcher FieldMatching, toGroup func(*T, string)) (*T, error) {
	list, e := LoadSlice(path, matcher, toGroup)
	if e != nil {
		return nil, e
	}
	if len(list) == 0 {
		return nil, ErrNoData
	}
	return list[0], nil
}

// SaveOne writes a single item to an INI file under a dedicated section title.
func SaveOne[T any](path string, matcher FieldMatching, sectionTitle string, item *T) error {
	return SaveSlice(path, matcher, func(*T) string { return sectionTitle }, item)
}

// LoadSlice reads an INI file where every section represents an instance of struct T.
// The toGroup callback assigns the INI section header (group name) to the unmarshaled struct.
func LoadSlice[T any](path string, matcher FieldMatching, toGroup func(*T, string)) ([]*T, error) {
	var out []*T
	var errs []error
	e := GetFromFile(path, func(cr ConfReader) error {
		var e []error
		cr.Range(func(group string, keys []ConfKeyer) {
			var bm T
			e = cr.UnmarshalGroup(group, &bm, matcher)
			if toGroup != nil {
				toGroup(&bm, group)
			}
			out = append(out, &bm)
			errs = append(errs, e...)
		})
		return errors.Join(errs...)
	})
	if e != nil {
		return nil, fmt.Errorf("load %q: %w", path, e)
	}
	return out, nil
}

// SaveSlice writes a collection of T items to an INI file, where each item becomes a section.
// The toTitle callback extracts the section header (group name) for each item.
func SaveSlice[T any](path string, matcher FieldMatching, toTitle func(*T) string, list ...*T) error {
	if path == "" {
		return files.ErrEmptyPath
	}
	if !files.IsExist(path) {
		os.WriteFile(path, nil, 0644) // Create empty file to allow conf to work.
	}

	conf := New()
	e := conf.SetFilePath(path)
	if e != nil {
		return e
	}

	var errs []error
	for _, item := range list {
		e = conf.MarshalGroup(toTitle(item), item, matcher)
		errs = append(errs, e)
	}

	e = errors.Join(errs...)
	if e != nil {
		return fmt.Errorf("save %q: %w", path, e)
	}

	e = conf.Save()
	if e != nil {
		return fmt.Errorf("save %q: %w", path, e)
	}
	return nil
}

// SaveSeq2 writes INI sections in a deterministic order using a sequence iterator [iter.Seq2].
// Each iteration yields a section header (group name) and its associated struct (item).
//
// path := "to/file"
// matcher := confini.MatchTagOrField
// list := func(yield func(string, any) bool) { // iter.Seq2[string, any]
//
//		if !yield("One", struct{ One int }{One: 1}) {
//			return
//		}
//		if !yield("Two", struct{ Two string }{Two: "TWO"}) {
//			return
//		}
//		// ...
//	}
//
// err := confini.SaveSeq2(path, matcher, list...)
func SaveSeq2(path string, matcher FieldMatching, seq iter.Seq2[string, any]) error {
	if path == "" {
		return files.ErrEmptyPath
	}

	conf := New()
	var errs []error
	for group, item := range seq {
		if group == "" || item == nil {
			continue
		}
		if err := conf.MarshalGroup(group, item, matcher); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("save %q: %w", path, errors.Join(errs...))
	}

	conf.filePath = path
	return conf.Save()
}

//
//-------------------------------------------------------------[ SLICE MUTEX ]--

type SliceMutex struct {
	Mu sync.RWMutex
}

func NewSliceMutex() *SliceMutex {
	return &SliceMutex{}
}

func (d *SliceMutex) LoadFile[T interface{ Type() string }](file string, toGroup func(*T, string)) ([]*T, error) {
	d.Mu.Lock()
	defer d.Mu.Unlock()
	list, e := LoadSlice(file, MatchTagOrField, toGroup)
	return list, e
}

// SaveFile saves a file to disk. Info or error is logged.
func (d *SliceMutex) SaveFile[T interface{ Type() string }](file string, fromGroup func(*T) string, list ...*T) error {
	d.Mu.Lock()
	defer d.Mu.Unlock()
	e := SaveSlice(file, MatchTagOrField, fromGroup, list...)
	return e
}
