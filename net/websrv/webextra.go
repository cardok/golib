package websrv

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path"
	"reflect"
	"strconv"
	"strings"
	"sync"
)

//
//----------------------------------------------------[ GET / SET JSON LISTS ]--

// ResourceList exposes thread-safe HTTP JSON endpoints (list, granular field
// update, and full slice save) backed by a shared slice and persistence callback.
type ResourceList[T any, L ~[]T] struct {
	Items    *L
	Mu       *sync.RWMutex
	IDFunc   func(T) string
	SaveFunc func() error
}

// ResourceLister defines the standard CRUD [Page] builders provided by [ResourceList].
type ResourceLister interface {
	RouteList(pattern, path string) Page
	RouteUpdate(pattern, path string) Page
	RouteSave(pattern, path string) Page
}

// NewResourceList creates a typed [ResourceList] for items with an initialized [sync.RWMutex].
func NewResourceList[T any, L ~[]T](items *L, idFunc func(T) string, saveFunc func() error) ResourceList[T, L] {
	return ResourceList[T, L]{
		Items:    items,
		IDFunc:   idFunc,
		SaveFunc: saveFunc,
		Mu:       &sync.RWMutex{},
	}
}

// RouteList creates a [Page] serving the full JSON-encoded slice via [ResourceList.HandleList].
func (rl ResourceList[T, L]) RouteList(subpath, suffix string) Page {
	return Page{
		SubPath: subpath + suffix,
		Call:    rl.HandleList,
		Desc:    subpath + " list as json",
	}
}

// RouteUpdate creates a handler [Page] applying query-string field edits via [ResourceList.HandleUpdate].
func (rl ResourceList[T, L]) RouteUpdate(subpath, suffix string) Page {
	return Page{
		SubPath: subpath + suffix,
		Call:    rl.HandleUpdate,
		Desc:    subpath + " update fields",
	}
}

// RouteSave creates a handler [Page] replacing the slice from a JSON request body via [ResourceList.HandleSave].
func (rl ResourceList[T, L]) RouteSave(subpath, suffix string) Page {
	return Page{
		SubPath: subpath + suffix,
		Call:    rl.HandleSave,
		Desc:    subpath + " append new",
	}
}

// HandleList writes the JSON-serialized slice under a read lock.
func (rl ResourceList[T, L]) HandleList(w http.ResponseWriter, req *http.Request) {
	rl.Mu.RLock()
	data, e := json.Marshal(*rl.Items)
	rl.Mu.RUnlock()

	if e != nil {
		// TODO: log
		http.Error(w, e.Error(), http.StatusInternalServerError)
		return
	}
	// TODO: log
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(data)
}

// HandleUpdate applies ?ID=<id>&field=<Field>:<Value> query mutations under a write lock
// and invokes [ResourceList.SaveFunc] when set.
func (rl ResourceList[T, L]) HandleUpdate(w http.ResponseWriter, req *http.Request) {
	q := req.URL.Query()
	id := q.Get("ID")
	if id == "" {
		// TODO: log
		http.Error(w, "missing ID parameter", http.StatusBadRequest)
		return
	}

	fields := make(map[string]string)
	for _, raw := range q["field"] {
		k, v, ok := strings.Cut(raw, ":")
		if ok && k != "" {
			fields[k] = v
		}
	}
	if len(fields) == 0 {
		// TODO: log
		http.Error(w, "no valid field=key:value provided", http.StatusBadRequest)
		return
	}

	rl.Mu.Lock()
	e := applyStructFields(*rl.Items, id, rl.IDFunc, fields)
	if e == nil && rl.SaveFunc != nil {
		e = rl.SaveFunc()
	}
	rl.Mu.Unlock()

	if e != nil {
		// TODO: log
		http.Error(w, e.Error(), http.StatusBadRequest)
		return
	}
	// TODO: log
	w.WriteHeader(http.StatusNoContent)
}

// HandleSave decodes a JSON array from the request body, replaces [ResourceList.Items]
// under a write lock, and invokes [ResourceList.SaveFunc] when set.
func (rl ResourceList[T, L]) HandleSave(w http.ResponseWriter, req *http.Request) {
	// sub.Post("/save", func(w http.ResponseWriter, req *http.Request) {
	var updated []T
	if err := json.NewDecoder(req.Body).Decode(&updated); err != nil {
		// TODO: log
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	rl.Mu.Lock()
	*rl.Items = updated
	var e error
	if rl.SaveFunc != nil {
		e = rl.SaveFunc()
	}
	rl.Mu.Unlock()

	if e != nil {
		// TODO: log
		http.Error(w, e.Error(), http.StatusInternalServerError)
		return
	}
	// TODO: log
	w.WriteHeader(http.StatusNoContent)
}

// applyStructFields applique les paires clé:valeur sur l'élément correspondant à id.
func applyStructFields[T any](items []T, id string, idFn func(T) string, fields map[string]string) error {
	for i := range items {
		item := items[i]
		if idFn(item) != id {
			continue
		}

		v := reflect.ValueOf(item).Elem()
		for fieldName, rawVal := range fields {
			f := v.FieldByName(fieldName)
			if !f.IsValid() || !f.CanSet() {
				return fmt.Errorf("unknown or unsettable field: %s", fieldName)
			}

			switch f.Kind() {
			case reflect.String:
				// Gère string ainsi que les types dérivés comme template.URL !
				f.SetString(rawVal)

			case reflect.Bool:
				b, e := strconv.ParseBool(rawVal)
				if e != nil {
					return fmt.Errorf("invalid bool for %s: %w", fieldName, e)
				}
				f.SetBool(b)

			case reflect.Int, reflect.Int64:
				n, e := strconv.ParseInt(rawVal, 10, 64)
				if e != nil {
					return fmt.Errorf("invalid int for %s: %w", fieldName, e)
				}
				f.SetInt(n)

			case reflect.Slice:
				if f.Type().Elem().Kind() != reflect.String {
					return fmt.Errorf("unsupported slice element type for %s", fieldName)
				}
				if strings.TrimSpace(rawVal) == "" {
					f.Set(reflect.ValueOf([]string{}))
				} else {
					parts := strings.Split(rawVal, ",")
					for j := range parts {
						parts[j] = strings.TrimSpace(parts[j])
					}
					f.Set(reflect.ValueOf(parts))
				}

			default:
				return fmt.Errorf("unsupported field kind %s for %s", f.Kind(), fieldName)
			}
		}
		return nil
	}
	return fmt.Errorf("item not found for ID: %s", id)
}

//
//-------------------------------------------------------------[ ASSE LOADER ]--

// AssetMode selects how [AssetLoader] reads static assets.
type AssetMode int

const (
	ModeEmbed  AssetMode = iota // Read from the compiled [embed.FS] (production).
	ModeOnce                    // Read from disk once and cache in memory.
	ModeReload                  // Re-read from disk on every HTTP request (development).
)

// AssetLoader serves static files across embedded, memory-cached, and live-reload disk modes.
type AssetLoader struct {
	mode  AssetMode
	fsys  fs.FS
	mu    sync.RWMutex
	cache map[string][]byte
}

// NewAssetLoader initializes an [AssetLoader] backed by embedded when mode is [ModeEmbed],
// or by diskDir otherwise.
func NewAssetLoader(mode AssetMode, diskDir string, embedded embed.FS, embedSubDir string) *AssetLoader {
	var fsys fs.FS
	switch mode {
	case ModeEmbed:
		sub, err := fs.Sub(embedded, embedSubDir)
		if err != nil {
			panic(err)
		}
		fsys = sub
	default:
		fsys = os.DirFS(diskDir)
	}

	return &AssetLoader{
		mode:  mode,
		fsys:  fsys,
		cache: make(map[string][]byte),
	}
}

// Handler returns an [http.HandlerFunc] serving file with the given Content-Type mime.
func (a *AssetLoader) Handler(file, mime string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, e := a.read(file)
		if e != nil {
			http.Error(w, e.Error(), http.StatusInternalServerError)
			return
		}
		// TODO: log
		w.Header().Set("Content-Type", mime)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(data)
	}
}

// HandlerRel returns an [http.HandlerFunc] that strips stripPrefix from the request path
// and serves the matching relative asset with mime.
func (a *AssetLoader) HandlerRel(stripPrefix, mime string) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		rel := strings.TrimPrefix(req.URL.Path, stripPrefix)
		rel = strings.TrimPrefix(path.Clean("/"+rel), "/")
		a.Handler(rel, mime)(w, req)
	}
}

func (a *AssetLoader) read(relPath string) ([]byte, error) {
	if a.mode == ModeOnce {
		a.mu.RLock()
		data, ok := a.cache[relPath]
		a.mu.RUnlock()
		if ok {
			return data, nil
		}
	}

	data, err := fs.ReadFile(a.fsys, relPath)
	if err != nil {
		return nil, err
	}

	if a.mode == ModeOnce {
		a.mu.Lock()
		a.cache[relPath] = data
		a.mu.Unlock()
	}
	return data, nil
}
