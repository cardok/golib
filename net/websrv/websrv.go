// Package websrv manages an on-demand HTTP server with independently
// enabled services.
//
// The server starts when the first service is activated and shuts down
// when no service remains active. Services can be registered, started,
// stopped and unregistered independently.
//
// The default [Service] instance provides monitoring endpoints for
// pprof, goroutine stacks and expvar. Additional servers can be created
// with [NewSrv].
//
// Service registration and state changes are not currently synchronized.
//
// TODO: fix possible race with private srv, list & started
// TODO: warn on prefix overlap
// TODO: set context
package websrv

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

var (
	// Service manages the default web service for the program.
	Service *Srv

	// DefaultHost is the default hostname used for the web service.
	DefaultHost = "localhost"

	// DefaultPort is the default port used for the web service.
	DefaultPort = 15610
)

// Errors.
var (
	ErrAlreadyKnown = errors.New("already known")
	ErrNotFound     = errors.New("not found")
	ErrFuncMissing  = errors.New("empty func")
)

// Init creates the default Service with a logger for monitoring.
// Only creates the service once, safe to call multiple times.
func Init(host string, port int) *Srv {
	if Service != nil {
		return Service
	}

	if host == "" {
		host = DefaultHost
	}
	if port <= 0 {
		port = DefaultPort
	}
	Service = NewSrv(host, port)

	return Service
}

type service struct {
	started bool
	call    http.HandlerFunc
	Pages   []Page
}

// Srv defines a web service handling subservices.
type Srv struct {
	Host string // Where to
	Port int    // Listen.

	favicon      []byte // Site icon.
	icontype     string // Icon mimetype.
	errStartFail func(error)
	list         map[string]*service // Registered services.
	ordered      []string            // Registered services. (just to get them always in same order for lists)
	srv          *http.Server        // Web server.

	logState    func(string, bool)
	logActivity func(state, path, origin, ua string)
}

// NewSrv creates a new web server managing multiple services.
// You better use the already created Service var.
func NewSrv(host string, port int) *Srv {
	srv := &Srv{
		Host: host,
		Port: port,
		list: make(map[string]*service),
		srv: &http.Server{
			ReadHeaderTimeout: 10 * time.Second,
			ReadTimeout:       10 * time.Second, //cfg.GetReadTimeout(),
			IdleTimeout:       120 * time.Second,
			MaxHeaderBytes:    1 << 16, // 64 KiB
		},
		// log: log,
	}
	return srv
}

func (s *Srv) SetLogActivity(logActivity func(state, path, origin, ua string)) *Srv {
	s.logActivity = logActivity
	return s
}

func (s *Srv) SetLogState(logState func(string, bool)) *Srv {
	s.logState = logState
	return s
}

func (s *Srv) SetStartFail(call func(error)) *Srv {
	s.errStartFail = call
	return s
}

// SetFavIcon sets the site icon for browsers.
func (s *Srv) SetFavIcon(icon []byte, contentType string) *Srv {
	s.favicon = icon
	s.icontype = contentType
	return s
}

// Scheme returns the service scheme: plain http for loopback, https otherwise.
func (s *Srv) Scheme() string {
	switch s.Host {
	case "localhost", "127.0.0.1", "::1":
		return "http"
	default:
		return "https"
	}
}

// URL returns the service location: scheme://host:port
func (s *Srv) URL(paths ...string) string {
	if s == nil {
		return ""
	}
	path := ""
	if len(paths) > 0 {
		path, _ = url.JoinPath(paths[0], paths[1:]...)
	}
	return new(url.URL{
		Scheme: s.Scheme(),
		Host:   net.JoinHostPort(s.Host, strconv.Itoa(s.Port)),
		Path:   path,
	}).String()
}

func (s *Srv) RegisterStart(key string, call http.HandlerFunc) error {
	e := s.Register(key, call)
	if e != nil {
		return e
	}
	return s.Start(key)
}

// Register registers the service matching the given prefix key.
func (s *Srv) Register(key string, call http.HandlerFunc) error {
	if call == nil {
		return fmt.Errorf("register web service: %w: %s", ErrFuncMissing, key)
	}
	_, ok := s.list[key]
	if ok {
		return fmt.Errorf("register web service: %w: %s", ErrAlreadyKnown, key)
	}
	s.list[key] = &service{
		call: call,
	}

	s.ordered = append(s.ordered, key)
	return nil
}

// Unregister unregisters the service matching the given prefix key.
func (s *Srv) Unregister(key string) error {
	_, ok := s.list[key]
	if !ok {
		return fmt.Errorf("register web service: %w: %s", ErrNotFound, key)
	}

	e := s.Stop(key)
	if e != nil {
		return e
	}

	delete(s.list, key)
	idx := slices.Index(s.ordered, key)
	s.ordered = slices.Delete(s.ordered, idx, idx)
	return nil
}

// Start starts the registered service matching the given prefix key.
func (s *Srv) Start(key string) error {
	svc, ok := s.list[key]
	if !ok {
		return fmt.Errorf("start web service: %w: %s", ErrNotFound, key)
	}

	isListening := s.needListen()
	svc.started = true

	if s.logState != nil {
		s.logState(key, true)
	}

	if isListening {
		return nil
	}

	go func() {
		s.srv.Addr = net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
		s.srv.Handler = s
		e := s.srv.ListenAndServe()
		if !errors.Is(e, http.ErrServerClosed) && e != nil {
			if s.errStartFail != nil {
				s.errStartFail(e)
			}
			svc.started = false
		}
	}()

	return nil
}

// Stop stops the registered service matching the given prefix key.
func (s *Srv) Stop(key string) error {
	svc, ok := s.list[key]
	if !ok {
		return fmt.Errorf("stop web service: %w: %s", ErrNotFound, key)
	}
	if !svc.started {
		return nil
	}

	svc.started = false

	if s.logState != nil {
		s.logState(key, false)
	}

	if !s.needListen() {
		return s.srv.Shutdown(context.Background()) // TODO: ctx
	}
	return nil
}

func (s *Srv) Shutdown(ctx context.Context) error {
	return s.srv.Shutdown(ctx)
}

// ServeHTTP forwards the web call to the services matching the url prefix.
func (s *Srv) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	url := req.URL.String()
	if req.URL.Path == "/favicon.ico" && s.favicon != nil {
		if s.logActivity != nil {
			s.logActivity("served", url, req.RemoteAddr, req.UserAgent())
		}
		rw.Header().Set("Content-Type", s.icontype)
		rw.Write(s.favicon)
		return
	}

	for prefix, svc := range s.list {
		if strings.HasPrefix(url, "/"+prefix) {
			if !svc.started {
				if s.logActivity != nil {
					s.logActivity("inactive", url, req.RemoteAddr, req.UserAgent())
				}
				return
			}
			if s.logActivity != nil {
				s.logActivity("served", url, req.RemoteAddr, req.UserAgent())
			}
			svc.call(rw, req)
			return
		}
	}
	if s.logActivity != nil {
		s.logActivity("refused", url, req.RemoteAddr, req.UserAgent())
	}
}

// Active returns the names of active services.
func (s *Srv) Active() []string {
	var list []string
	for _, key := range s.ordered {
		svc := s.list[key]
		if svc.started {
			list = append(list, key)
		}
	}
	return list
}

func (s *Srv) needListen() bool {
	for _, service := range s.list {
		if service.started {
			return true
		}
	}
	return false
}
