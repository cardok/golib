// Package fmtmpl parses and renders Go text and HTML templates with custom helper functions.
package fmtmpl

import (
	"fmt"
	"os"
	"strings"
	"text/template"

	"github.com/cardok/golib/maped"
)

//
//----------------------------------------------------------------[ TEMPLATE ]--

// Template defines a template formatter.
// Can be used in applet config struct with a "default" tag.
type Template struct {
	*template.Template // extends the basic template.
	FilePath           string
}

// New creates a template.
func New(name, content string, funcs ...template.FuncMap) (*Template, error) {
	fns := template.FuncMap{}
	maped.Merge(fns, funcs...)

	tmpl, e := template.New(name).Funcs(fns).Parse(content)
	if e != nil {
		return nil, e
	}

	return &Template{
		Template: tmpl,
	}, nil
}

// ToString executes a template function with the given data.
func (t *Template) ToString(funcName string, data any) (string, error) {
	if t.Template == nil {
		return "", fmt.Errorf("template %w: %s", os.ErrInvalid, t.FilePath) // TODO: improve errs
	}
	var buff strings.Builder
	e := t.ExecuteTemplate(&buff, funcName, data)
	return buff.String(), e
}

// Execute executes a full template with the given data.
func (t *Template) Execute(data any) (string, error) {
	if t.Template == nil {
		return "", fmt.Errorf("template %w: %s", os.ErrInvalid, t.FilePath)
	}
	var buff strings.Builder
	e := t.Template.Execute(&buff, data)
	return buff.String(), e
}

func Execute(data any, content string, funcs ...template.FuncMap) (string, error) {
	tmpl, e := New("", content, funcs...)
	if e != nil {
		return "", e
	}
	return tmpl.Execute(data)
}

func ExecuteFunc(data any, content string, funcs template.FuncMap) (string, error) {
	tmpl, e := template.New("name").Funcs(funcs).Parse(content)
	if e != nil {
		return "", e
	}
	return new(Template{Template: tmpl}).Execute(data)
}

// // NewTemplate creates a template with the given file path.
// func NewTemplate(name, appdir string) (*Template, error) {
// 	paths := []string{
// 		// filepath.Join(appdir, SubDirTemplate, name+".tmpl"), // short template name in templates dir.
// 		// filepath.Join(appdir, SubDirTemplate, name),         // template name with ext in templates dir.
// 		filepath.Clean(name),                                // full path to exact filename.
// 	}
// 	funcs := template.FuncMap{
// 		"header":   gtktext.Bold,
// 		"big":      gtktext.Big,
// 		// "fmtTime":  humanize.Time,
// 		// "fmtBytes": humanize.IBytes,
// 	}

// 	// fmt.Println("template", name, paths)

// 	for _, path := range paths {
// 		if !files.IsExist(path) {
// 			continue
// 		}
// 		var e error
// 		path, e = filepath.EvalSymlinks(path)
// 		if e != nil {
// 			return nil, e
// 		}

// 		tmpl, e := template.New(name).Funcs(funcs).ParseFiles(path)

// 		if e != nil {
// 			return nil, e
// 		}

// 		return &Template{
// 			FilePath: path,
// 			Template: tmpl,
// 		}, nil
// 	}

// 	// if name == "report" { // Special case for internal template.
// 	// 	tmpl, e := template.New(name).Funcs(funcs).Parse(templates.Report)
// 	// 	if e != nil {
// 	// 		return nil, fmt.Errorf("template report: %w", e)
// 	// 	}
// 	// 	return &Template{
// 	// 		Template: tmpl,
// 	// 	}, nil
// 	// }
// 	return nil, fmt.Errorf("template %w: %s", derr.NotFound, name)
// }
