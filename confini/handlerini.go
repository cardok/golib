package confini

import (
	"io/fs"

	"github.com/cardok/golib/logr"
	"github.com/cardok/golib/slic"
)

//
//-----------------------------------------------------------------[ HANDLER ]--

// Configer defines the client interface for [Handler].
type Configer interface {
	Log() logr.Printer
	File() string
}

// Handler defines a simple ini config load/saver.
type Handler[T Configer] struct {
	file     string       // File location.
	dispName string       // Logger display prefix
	log      logr.Printer //
}

// Init will create a config loader and its file if missing.
// Returns true if load is needed.
func (h *Handler[T]) Init(log logr.Printer, dispName, file string, defData []byte, dirMode fs.FileMode) (bool, error) {
	if h.file != "" { // Init already done.
		return false, nil
	}

	e := CreateOrUpgradeFile(file, defData, dirMode) // Create file if needed.
	if log.Err(e, dispName+" init file") {
		return false, e
	}

	*h = Handler[T]{ // Create our user settings
		file:     file,
		dispName: dispName,
		log:      log,
	}
	return true, nil
}

// Load loads the ini config data.
func (cs *Handler[T]) Load(obj *T, fieldKey FieldMatching) error {
	sav := *cs
	ptr := obj
	//  e := LoadFull(cs.Log(), cs.File(), &ptr, fieldKey)

	cfg, e := OpenFile(cs.File())
	if e != nil {
		return e
	}
	errs := slic.Errs(cfg.Unmarshal(&ptr, fieldKey))
	*obj = *ptr // Force ptr value as object is recreated.
	*cs = sav   // Force value of handler as it's set to blank by unmarshal.

	return errs.Join()
}

// Log returns the logger.
func (cs Handler[T]) Log() logr.Printer {
	return cs.log
}

// File returns the config file path.
func (cs Handler[T]) File() string {
	return cs.file
}

// DispName returns the log prefix to use.
func (cs Handler[T]) DispName() string {
	return cs.dispName
}
