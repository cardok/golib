// Package wfmt wraps web payloads into self-contained [RouteFunc] handlers:
// each carries its bytes, MIME type and status code, and adapts to
// [http.HandlerFunc] with Content-Type.
//
// Payloads come from rendered strings with fluent MIME builders ([NewRender],
// then [Render.HTML], [Render.JSON]...), files read once or reloaded on every
// request ([NewRenderFile], [NewRenderFileReload]), parsed templates
// ([NewRenderTemplate]) and marshaled JSON ([NewJSON]).
package wfmt

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/cardok/golib/maped"
)

//
//--------------------------------------------------------------[ ROUTE FUNC ]--

// RouteFunc defines a self-contained HTTP handler returning raw response bytes,
// a Content-Type MIME string, and an HTTP status code (defaulting to 200 when 0).
type RouteFunc func() (data []byte, mime string, code uint)

// Handler adapts [RouteFunc] to [http.HandlerFunc], setting Content-Type and CORS headers.
func (route RouteFunc) Handler(w http.ResponseWriter, r *http.Request) {
	data, mime, code := route()
	if mime != "" {
		w.Header().Set("Content-Type", mime)
	}
	w.WriteHeader(int(code))
	_, _ = w.Write(data)
}

// ToHandlerFile serves files live from baseDir after stripping pathPrefix from the request URL.
func ToHandlerFile(baseDir, pathPrefix, mime string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		clean := path.Clean("/" + strings.TrimPrefix(r.URL.Path, pathPrefix))
		NewRenderFileReload(filepath.Join(baseDir, clean), mime).Handler(w, r)
	}
}

//
//------------------------------------------------------------------[ RENDER ]--

// Render wraps raw response bytes with fluent HTTP MIME-type and status-code builders.
type Render []byte

// NewRender converts str into a [Render] payload.
func NewRender(str string) Render { return Render(str) }

// Func builds a [RouteFunc] with the given mime (appending charset=utf-8 for text/*
// and application/json when absent) and HTTP status code.
func (b Render) Func(mime string, code uint) RouteFunc {
	if (strings.HasPrefix(mime, "text/") || mime == "application/json") && !strings.Contains(mime, "charset") {
		mime += "; charset=utf-8"
	}
	return func() ([]byte, string, uint) { return b, mime, code }
}

// Mime returns a 200 OK [RouteFunc] with the specified Content-Type mime.
func (b Render) Mime(mime string) RouteFunc { return b.Func(mime, http.StatusOK) }

// HTML returns a 200 OK text/html [RouteFunc].
func (b Render) HTML() RouteFunc { return b.Mime("text/html") }

// Plain returns a 200 OK text/plain [RouteFunc].
func (b Render) Plain() RouteFunc { return b.Mime("text/plain") }

// JS returns a 200 OK text/javascript [RouteFunc].
func (b Render) JS() RouteFunc { return b.Mime("text/javascript") }

// JSON returns a 200 OK application/json [RouteFunc].
func (b Render) JSON() RouteFunc { return b.Mime("application/json") }

// CSS returns a 200 OK text/css [RouteFunc].
func (b Render) CSS() RouteFunc { return b.Mime("text/css") }

// Error returns a text/plain [RouteFunc] with the given HTTP error status code.
func (b Render) Error(code uint) RouteFunc { return b.Func("text/plain", code) }

// NewRenderFile reads path from disk once and returns a [RouteFunc] with mime,
// or a 404 text/plain error response if the file cannot be read.
func NewRenderFile(path string, mime string) RouteFunc {
	// fmt.Println("ROUTED OR NOT, HERE I COME")
	txt, e := os.ReadFile(path)
	if e != nil {
		return NewRender(e.Error()).Error(http.StatusNotFound)
	}
	return Render(txt).Func(mime, http.StatusOK)
}

// NewRenderFileReload returns a [RouteFunc] that re-reads path from disk on every request.
func NewRenderFileReload(path, mime string) RouteFunc {
	return func() ([]byte, string, uint) {
		return NewRenderFile(path, mime)()
	}
}

// NewRenderTemplate parses tmpl once with optional tmplFuncs and returns a [RouteFunc]
// that executes the template against getdata() on each request.
func NewRenderTemplate[T any](tmpl string, mime string, getdata func() T, tmplFuncs ...template.FuncMap) RouteFunc {
	dst := template.FuncMap{}
	daTmpl, e := template.New("start").Funcs(maped.Merge(dst, tmplFuncs...)).Parse(tmpl)
	if e != nil {
		fmt.Println("template error", e.Error())                                 // TODO: improve local logging.
		return NewRender("template error").Error(http.StatusInternalServerError) // Internal not displayed.
	}
	return func() ([]byte, string, uint) {
		var b bytes.Buffer
		e := daTmpl.Execute(&b, getdata())
		if e != nil {
			fmt.Println("template error", e.Error())                            // TODO: improve local logging.
			return NewRender(e.Error()).Error(http.StatusInternalServerError)() // TODO: check if display
		}
		return Render(b.Bytes()).Mime(mime)()
	}

}

// NewJSON marshals data to JSON and returns an application/json [RouteFunc],
// or a 500 text/plain error response if marshaling fails.
func NewJSON(data any) (RouteFunc, error) {
	b, e := json.Marshal(data)
	if e != nil {
		return NewRender(e.Error()).Error(http.StatusInternalServerError), e
	}
	return Render(b).JSON(), nil
}
