package websrv

import (
	"bufio"
	"errors"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"net/netip"
	"reflect"
	"runtime"
	"strings"
	"time"
)

// -----------------------------------------------------[ ROUTED: {{ .Prefix }} ]--
const TmplRoutes = `
//{{ .Header }}
{{ range .Rows }}
## {{ .Path }}
{{ if .Title }}
Title=      {{ .Title }}{{ end }}
State=      {{ .Active }}
Security=   {{ .Security }}{{ with .Method }}
Method=     {{ printf "%-6s" . }}{{- end }}
HandlerFunc={{ .HandlerName }}
{{- if .Desc }}
Desc=       {{ .Desc }}{{- end }}
{{ end }}`

var defaultRoutesTmpl = template.Must(template.New("routes").Parse(TmplRoutes))

//--------------------------------------------------------------------[ PAGE ]--

// PageFunc is a declarative handler returning structured output for layout wrapping.
type PageFunc func(r *http.Request) Result

// Result carries the output of a declarative [PageFunc].
type Result struct {
	Title   string // Overrides [Page.Title] when set.
	Header  string // Optional secondary sub-navigation bar.
	Content []byte // Raw body (HTML fragment, JSON, plain text).
	MIME    string // Defaults to "text/html; charset=utf-8" when Raw is false.
	Code    int    // Defaults to http.StatusOK.
	Raw     bool   // Bypass section layout wrapping (for JSON, WS, assets).
	Err     error  // Logged by middleware; triggers error page when Code >= 400.
}

// Page declares a routed endpoint with its metadata, access policy, and handler.
type Page struct {
	Title    string           // Displayed string (empty hides from navigation).
	SubPath  string           // Routed path for links (starts with '/').
	Method   string           // HTTP method (defaults to http.MethodGet).
	Match    string           // Optional router pattern override (uses SubPath when unset).
	Call     http.HandlerFunc // Route handler.
	Active   bool             // Only mount/answer when true.
	Security Exposure         // Network access restriction (0=internal, 1=/32, 9=/24, 33=/0).
	Desc     string           // Human-readable route documentation.
}

//-----------------------------------------------------------------[ SECTION ]--

// Section groups routed [Page] entries under a common prefix with shared security and logging.
type Section struct {
	Prefix string
	Log    func(LogEntry)
	Pages  []Page

	Layout *template.Template // Expects {{.Title}}, {{.Nav}}, {{.SubHeader}}, {{.Content}}.
	Check  func(Exposure, *http.Request) error
}

// Append adds pages to the table. Use before [Section.Mount]ing the router.
func (s *Section) Append(pages ...Page) {
	s.Pages = append(s.Pages, pages...)
}

// SetGlobalAccess sets common status for all routes.
func (s *Section) SetGlobalAccess(active bool, expo Exposure) {
	for i := range s.Pages {
		s.Pages[i].Active = active
		s.Pages[i].Security = expo
	}
}

// BuildNav renders an HTML <nav> bar from all active [Page] entries with a non-empty Title.
func (s *Section) BuildNav() template.HTML {
	var b strings.Builder
	b.WriteString("<nav>")
	for _, p := range s.Pages {
		if p.Active && p.Title != "" {
			fmt.Fprintf(&b, `<a href="%s%s">%s</a> `, s.Prefix, p.SubPath, template.HTMLEscapeString(p.Title))
		}
	}
	b.WriteString("</nav>")
	return template.HTML(b.String())
}

// BuildMux mounts the [Section] onto a standard library [*http.ServeMux] (Go 1.22+).
// This is the basic entry point.
func (s *Section) BuildMux() *http.ServeMux {
	mux := http.NewServeMux()
	s.Mount(func(method, pattern string, h http.HandlerFunc) {
		mux.HandleFunc(method+" "+pattern, h)
	})
	return mux
}

//-----------------------------------------------------------------[ ROUTING ]--

// LogEntry holds structured telemetry for a single routed HTTP request.
type LogEntry struct {
	Outcome  Outcome
	Code     int
	Method   string
	Path     string
	Remote   string
	Security Exposure
	Duration time.Duration
}

// Mount iterates over active [Page] entries, wraps each handler with [Exposure] enforcement
// and outcome logging, and passes the resolved method, pattern, and handler to register.
func (s *Section) Mount(register func(method, pattern string, h http.HandlerFunc)) {
	for _, p := range s.Pages {
		if !p.Active || p.Call == nil {
			continue
		}
		method := p.Method
		if method == "" {
			method = http.MethodGet
		}
		pattern := s.Prefix + p.SubPath
		if p.Match != "" {
			pattern = s.Prefix + p.Match
		}
		register(method, pattern, s.Wrap(p))
	}
}

// Wrap enforces [Page.Security] and reports [OutcomeAccept], [OutcomeReject], or [OutcomeFail]
// along with the HTTP status code via [Section.Log].
func (s *Section) Wrap(p Page) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		if !p.Security.Allow(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			s.emitLog(LogEntry{
				Outcome:  OutcomeReject,
				Code:     http.StatusForbidden,
				Method:   r.Method,
				Path:     r.URL.Path,
				Remote:   r.RemoteAddr,
				Security: p.Security,
				Duration: time.Since(start),
			})
			return
		}

		rec := &statusRecorder{ResponseWriter: w, code: http.StatusOK}
		p.Call(rec, r)

		outcome := OutcomeAccept
		if rec.code >= http.StatusBadRequest {
			outcome = OutcomeFail
		}
		s.emitLog(LogEntry{
			Outcome:  outcome,
			Code:     rec.code,
			Method:   r.Method,
			Path:     r.URL.Path,
			Remote:   r.RemoteAddr,
			Security: p.Security,
			Duration: time.Since(start),
		})
	}
}

func (s *Section) emitLog(entry LogEntry) {
	if s.Log != nil {
		s.Log(entry)
	}
}

//---------------------------------------------------------------------[ DOC ]--

// RouteDoc holds inspected metadata for a single [Page] in a [Section].
type RouteDoc struct {
	Page
	Path        string
	HandlerName string
}

// String renders the [Section] route specification using [TmplRoutes].
func (s *Section) String() string {
	header := "[ ROUTED " + s.Prefix + " ]——"
	header = strings.Repeat("—", 78-len(header)) + header // Budget is 78, either for "# " or '//'.

	var b strings.Builder
	_ = defaultRoutesTmpl.Execute(&b, map[string]any{
		"Header": header,
		"Prefix": s.Prefix,
		"Rows":   s.Describe(),
	})
	return b.String()
}

// Describe returns structured metadata for all declared routes in the [Section].
func (s *Section) Describe() []RouteDoc {
	rows := make([]RouteDoc, 0, len(s.Pages))
	for _, p := range s.Pages {

		pattern := p.SubPath
		if p.Match != "" {
			pattern = p.Match
		}
		rows = append(rows, RouteDoc{
			Page:        p,
			Path:        s.Prefix + pattern,
			HandlerName: strings.TrimSuffix(funcName(p.Call), "-fm"),
		})
	}
	return rows
}

//------------------------------------------------------------------[ TYPES ]--

// Outcome classifies the security and execution result of a routed request.
type Outcome uint8

const (
	OutcomeAccept Outcome = iota // Passed security check and handler returned < 400.
	OutcomeReject                // Blocked by [Exposure] policy (403).
	OutcomeFail                  // Passed security check but handler returned >= 400.
)

func (o Outcome) String() string {
	switch o {
	case OutcomeAccept:
		return "accept"
	case OutcomeReject:
		return "reject"
	case OutcomeFail:
		return "fail"
	default:
		return "unknown"
	}
}

//---------------------------------------------------------------[ SECURITY ]--

// Exposure defines network access restriction as a monotonic index (0..33).
//
// Value is 33 - NetMask. Reverse CIDR with zero-value as fail-closed ([ExpInternal]):
//
//	0  -> internal only (in-memory scheme dispatch, no TCP)
//	1  -> /32 (loopback only)
//	5  -> /28 (office subnet / 16 IPs)
//	9  -> /24 (local LAN /24)
//	33 -> /0  (all / WAN)
type Exposure uint8

const (
	ExpInternal Exposure = 0  // In-memory / custom scheme dispatch only.
	ExpLoopback Exposure = 1  // /32 loopback interface only.
	ExpOffice   Exposure = 4  // /29 small subnet (8 addresses).
	ExpLAN      Exposure = 9  // /24 local network segment.
	ExpWAN      Exposure = 33 // /0 unrestricted access.
)

// Bits returns the IPv4 CIDR prefix length (32 down to 0), or -1 when [ExpInternal].
func (e Exposure) Bits() int {
	if e == ExpInternal {
		return -1
	}
	if e > ExpWAN {
		return 0
	}
	return 33 - int(e)
}

// String returns the formated text for the [Exposure].
func (e Exposure) String() string {
	switch e {
	case ExpInternal:
		return "0: internal (in-memory only)"
	case ExpLoopback:
		return "1: /32 (loopback)"
	case ExpOffice:
		return "4: /29 (subnet 8 IPs)"
	case ExpLAN:
		return "9: /24 (LAN)"
	case ExpWAN:
		return "33: /0 (WAN / all)"
	default:
		bits := e.Bits()
		return fmt.Sprintf("%d: /%d (%d IPs)", e, bits, uint64(1)<<(32-bits))
	}
}

// ExposureOptions returns the 34 ordered labels (0..33) for UI dropdowns (e.g. cfbuild intChoose).
func ExposureOptions() []string {
	opts := make([]string, 34)
	for i := range opts {
		opts[i] = Exposure(i).String()
	}
	return opts
}

// Allow reports whether req satisfies the [Exposure] CIDR policy relative to the server's local IP.
func (e Exposure) Allow(req *http.Request) bool {
	if req.RemoteAddr == "" {
		return true // In-memory dispatch (wvroute: home://, data://, debug://).
	}
	if e == ExpInternal {
		return false
	}
	if e >= ExpWAN {
		return true
	}

	remoteAP, err := netip.ParseAddrPort(req.RemoteAddr)
	if err != nil {
		return false
	}
	remoteIP := remoteAP.Addr().Unmap()
	if remoteIP.IsLoopback() {
		return true // Loopback is always allowed for >= ExpLoopback (/32..0).
	}
	if e == ExpLoopback {
		return false
	}

	// Compare client IP against the local interface IP that accepted the connection.
	localAddr, ok := req.Context().Value(http.LocalAddrContextKey).(net.Addr)
	if !ok {
		return false
	}
	localAP, err := netip.ParseAddrPort(localAddr.String())
	if err != nil {
		return false
	}
	localIP := localAP.Addr().Unmap()

	// Scale IPv4 prefix length to IPv6 when needed (/24 -> /120, /29 -> /125).
	bits := e.Bits()
	if remoteIP.Is6() && localIP.Is6() {
		bits = 128 - (32 - bits)
	} else if remoteIP.Is4() != localIP.Is4() {
		return false
	}

	prefix, err := localIP.Prefix(bits)
	if err != nil {
		return false
	}
	return prefix.Contains(remoteIP)
}

//-----------------------------------------------------------------[ HELPERS ]--

func funcName(fn any) string {
	if fn == nil {
		return ""
	}
	v := reflect.ValueOf(fn)
	if v.Kind() != reflect.Func || v.IsNil() {
		return ""
	}
	if pc := runtime.FuncForPC(v.Pointer()); pc != nil {
		return pc.Name()
	}
	return ""
}

type statusRecorder struct {
	http.ResponseWriter
	code int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.code = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	h, ok := r.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, errors.New("underlying ResponseWriter does not support Hijack")
	}
	return h.Hijack()
}

func (r *statusRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}
