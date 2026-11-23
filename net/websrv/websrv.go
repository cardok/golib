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
	"expvar"
	"fmt"
	"net"
	"net/http"
	"net/http/pprof" // Web service for pprof.
	"net/url"
	"runtime"
	"strconv"
	"strings"

	"github.com/maruel/panicparse/v2/stack/webstack"
)

// Monitoring registered services.
const (
	PathPprof   = "debug/pprof/"
	PathThreads = "debug/threads/"
	PathVars    = "debug/vars"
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

// Logger defines reporting methods used. See [logr.Logger]
type Logger interface {
	Debug(msg string, more ...any)
	Info(msg string, more ...any)
	Err(e error, msg ...any) (fail bool)
	GoAsync(name string, call func())
}

// Init creates the default Service with a logger for monitoring.
// Only creates the service once, safe to call multiple times.
func Init(log Logger, host string, port int) *Srv {
	if Service != nil {
		return Service
	}

	expvar.Publish("goroutines", expvar.Func(func() interface{} { return runtime.NumGoroutine() }))

	if host == "" {
		host = DefaultHost
	}
	if port <= 0 {
		port = DefaultPort
	}
	Service = NewSrv(log, host, port)
	return Service
}

type service struct {
	started bool
	call    http.HandlerFunc
	log     Logger
}

// Srv defines a web service handling subservices.
type Srv struct {
	Host string // Where to
	Port int    // Listen.

	list map[string]*service // Registered services.
	srv  *http.Server        // Web server.
	log  Logger              // Logger.
}

// NewSrv creates a new web server managing multiple services.
// You better use the already created Service var.
func NewSrv(log Logger, host string, port int) *Srv {
	srv := &Srv{
		Host: host,
		Port: port,
		list: make(map[string]*service),
		log:  log,
	}
	srv.Register(PathPprof, pprof.Index)
	srv.Register(PathThreads, webstack.SnapshotHandler)
	srv.Register(PathVars, expvar.Handler().ServeHTTP)
	return srv
}

// URL returns the service location: host:port
func (s *Srv) URL() string {
	if s == nil {
		return ""
	}
	return net.JoinHostPort(s.Host, strconv.Itoa(s.Port))
	// return s.Host + ":" + strconv.Itoa(s.Port)
}

// LinkPProf returns the pprof URL.
func (s *Srv) LinkPProf() *url.URL {
	return &url.URL{Scheme: "http", Host: s.URL(), Path: PathPprof}
}

// LinkThreads returns the pprof URL.
func (s *Srv) LinkThreads() *url.URL {
	return &url.URL{Scheme: "http", Host: s.URL(), Path: PathThreads}
}

// LinkVars returns the pprof URL.
func (s *Srv) LinkVars() *url.URL {
	return &url.URL{Scheme: "http", Host: s.URL(), Path: PathVars}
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
		log:  s.log,
	}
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

	s.log.Info("web service", key, "started:", fmt.Sprintf("http://%s/%s/", s.URL(), key))

	if isListening {
		return nil
	}
	s.log.GoAsync("dock: web service", func() {
		s.srv = &http.Server{Addr: s.URL(), Handler: s}
		e := s.srv.ListenAndServe()
		if !errors.Is(e, http.ErrServerClosed) && svc.log.Err(e, "start web server") {
			svc.started = false
		}
	})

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
	s.log.Info("web service", key, "stopped")

	if !s.needListen() {
		e := s.srv.Shutdown(context.TODO())
		s.log.Err(e, "stop web server")
		return e
	}
	return nil
}

// ServeHTTP forwards the web call to the services matching the url prefix.
func (s *Srv) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	url := req.URL.String()

	for prefix, svc := range s.list {
		if strings.HasPrefix(url, "/"+prefix) {
			if !svc.started {
				s.log.Debug("inactive", req.RemoteAddr+" asked "+url+"  UA="+req.UserAgent())
				return
			}
			svc.log.Debug("served  ", req.RemoteAddr+" asked "+url+"  UA="+req.UserAgent())
			svc.call(rw, req)
			return
		}
	}
	s.log.Debug("refused ", req.RemoteAddr+" asked "+url+"  UA="+req.UserAgent())
}

// Active returns the names of active services.
func (s *Srv) Active() []string {
	var list []string
	for name, svc := range s.list {
		if svc.started {
			list = append(list, name)
		}
	}
	return list
}

// IsMonitored returns whether monitoring pages are active or not.
func (s *Srv) IsMonitored() bool {
	return s.list[PathPprof].started
}

// SetMonitored sets if monitoring pages are active or not.
func (s *Srv) SetMonitored(setActive bool) {
	svc := s.list[PathPprof]
	if setActive && !svc.started {
		s.Start(PathPprof)
		s.Start(PathThreads)
		s.Start(PathVars)

	} else if !setActive && svc.started {
		s.Stop(PathPprof)
		s.Stop(PathThreads)
		s.Stop(PathVars)
	}
}

func (s *Srv) needListen() bool {
	for _, service := range s.list {
		if service.started {
			return true
		}
	}
	return false
}
