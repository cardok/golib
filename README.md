# golib - Base toolkit for files, network and more.

[![Go Reference](https://pkg.go.dev/github.com/cardok/golib)](https://pkg.go.dev/github.com/cardok/golib)

```sh
go get github.com/cardok/golib
```

* **[confini](https://pkg.go.dev/github.com/cardok/golib/confini)** - INI configuration parsing, reflection-based   struct mapping, generic value access
* **[files](https://pkg.go.dev/github.com/cardok/golib/files)** - Filesystem helpers, file I/O, JSON persistence and archive extraction  
    └─ **[fileaccess](https://pkg.go.dev/github.com/cardok/golib/files/fileaccess)** - Serializes file access.
* **[gens](https://pkg.go.dev/github.com/cardok/golib/gens)** - Generic helpers for conditional values, numeric ranges and iterator sequences
* **[logr](https://pkg.go.dev/github.com/cardok/golib/logr)** - Simple colored info and errors logger
* **[maped](https://pkg.go.dev/github.com/cardok/golib/maped)** - Maps utilities
* net  
    ├─ **[websrv](https://pkg.go.dev/github.com/cardok/golib/net/websrv)** - Manages an on-demand HTTP server with independently enabled services  
    └─ **[wget](https://pkg.go.dev/github.com/cardok/golib/net/wget)** - Retrieves content from the network
* **[reveal](https://pkg.go.dev/github.com/cardok/golib/reveal)** - Struct reflection utilities
* **[slic](https://pkg.go.dev/github.com/cardok/golib/slic)** - Slices utilities
* text  
    ├─ **[bytesize](https://pkg.go.dev/github.com/cardok/golib/text/bytesize)** - Formats sizes with units  
    ├─ **[color](https://pkg.go.dev/github.com/cardok/golib/text/color)** - Formats colored terminal output  
    ├─ **[fmtmpl](https://pkg.go.dev/github.com/cardok/golib/text/fmtmpl)** - Render go templates  
    ├─ **[gtktext](https://pkg.go.dev/github.com/cardok/golib/text/gtktext)** - Formats strings for Pango / GTK markup  
    ├─ **[linesplit](https://pkg.go.dev/github.com/cardok/golib/text/linesplit)** - Provides a Writer with a callback for every line  
    ├─ **[strhelp](https://pkg.go.dev/github.com/cardok/golib/text/strhelp)** - String utilities  
    └─ **[tablist](https://pkg.go.dev/github.com/cardok/golib/text/tablist)** - Simple colored console table formatter

valuer - Stores and converts a pointer to an arbitrary value // *TODO: removal process.*
