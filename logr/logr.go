/*
Package logr provides a simple colored info and error logger with action tracking.

Errors will be displayed only if they are valid, so you can send all your errors
without having to bother if they are filled or not.
You just have to use it with all errors you want to be displayed and sort the others.

98% code coverage in examples.
*/
package logr

import (
	"github.com/google/shlex" // Parse exec command.

	"github.com/cardok/golib/slic"

	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// Logs provides a default history logger.
var Logs = NewHistory()

var (
	ErrEmptyPath = errors.New("empty path")
)

//
//--------------------------------------------------[ INTERFACES FROM CDTYPE ]--

// Printer prints info in the console.
type Printer interface {

	// Debug is to be used every time a useful step is reached in your module
	// activity. It will display the flood to the user only when the debug flag is
	// enabled.
	//
	Debug(msg string, more ...any)

	// Debugf log a new debug message with arguments formatting.
	//
	Debugf(msg, format string, args ...any)

	// Info displays normal informations on the standard output, with the first param in green.
	//
	Info(msg string, more ...any)

	// Infof log a new info message with arguments formatting.
	//
	Infof(msg, format string, args ...any)

	// Warn test and log the error as warning type. Return true if an error was found.
	//
	Warn(e error, msg ...any) (fail bool)

	// NewWarn log a new warning.
	//
	NewWarn(msg string, args ...any)

	// Warnf log a new warning with arguments formatting.
	//
	Warnf(msg, format string, args ...any)

	// Err test and log the error as Error type. Return true if an error was found.
	//
	Err(e error, msg ...any) (fail bool)

	// NewErr log a new error.
	//
	NewErr(e string, msg ...any)

	// Errorf log a new error with arguments formatting.
	//
	Errorf(msg, format string, args ...any)
}

// Logger defines the interface for reporting information.
type Logger interface {
	Printer // extends the log printer.
	LogFmt  // extends the log formater.

	// SetDebug change the debug state of the logger.
	// Only enable or disable messages send with the Debug command.
	//
	SetDebug(debug bool) Logger

	// GetDebug gets the debug state of the logger.
	//
	GetDebug() bool

	// SetName set the displayed and forwarded name for the logger.
	//
	SetName(name string) Logger

	// SetFmt sets the formatter.
	//
	SetFmt(logfmt LogFmt) Logger

	// SetQuit sets the stop program command for Async crash recovery (better than a simple panic).
	//
	// SetQuit(quit func()) Logger

	// SetLogOut connects the optional forwarder to the logger.
	//
	SetLogOut(LogOut) Logger

	// LogOut returns the optional forwarder of the logger.
	//
	LogOut() LogOut

	//
	//
	//
	//
	// TODO: cut that part.

	// ExecShow run a command with output forwarded to console and wait.
	//
	ExecShow(command string, args ...string) error

	// ExecSync run a command with and grab the output to return it when finished.
	//
	ExecSync(command string, args ...string) (string, error)

	// ExecAsync run a command with output forwarded to console but don't wait for its completion.
	// Errors will be logged.
	//
	ExecAsync(command string, args ...string) error

	// ExecCmd provides a generic command with output forwarded to console.
	//
	ExecCmd(command string, args ...string) *exec.Cmd

	// ExecShlex parse the command with shlex before returning an ExecCmd.
	//
	ExecShlex(command string, args ...string) (*exec.Cmd, error)

	// PlaySound plays a sound file.
	//
	PlaySound(file string) error

	// Recover from crash. Use with defer before a dangerous action.
	//
	// Recover()

	// GoTry launch a secured go routine. Panic will be recovered and logged.
	//
	GoTry(name string, call func())

	GoAsync(name string, call func())

	// ListRoutines lists all active routines launched by the logger.
	//
	ListRoutines() []LaunchedAction // map[time.Time]string

	// DEV is like Info, but to be used by the dev for his temporary tests (easier to grep).
	//
	DEV(msg string, more ...any)
}

// LogOut defines the interface for log forwarding.
type LogOut interface {
	LogFmt // extends the log formater.

	Raw(sender, msg string)
	Msg(level LogLevel, sender, msg string, more ...any)
	Err(e error, level LogLevel, sender, msg string)
	List() []LogMsg
}

// LogFmt defines the log formater display options.
type LogFmt interface {
	FormatMsg(level LogLevel, sender, msg string, more ...any) string
	FormatErr(e error, level LogLevel, sender string, msg ...any) string
	SetTimeFormat(format string)
	SetColorName(func(string) string)
	SetColorInfo(func(string) string)
	SetColorDebug(func(string) string)
	SetColorDEV(func(string) string)
	SetColorWarn(func(string) string)
	SetColorError(func(string) string)
}

// LogMsg defines a single log message.
type LogMsg struct {
	Text   string
	Sender string
	Time   time.Time
}

// LogLevel defines the log level of a message.
type LogLevel int

// Logging Levels
const (
	LevelUnknown LogLevel = iota
	LevelInfo             // Those are with Msg
	LevelDebug            //
	LevelDEV              //
	LevelWarn             // Those are with Err
	LevelError            //
)

// LaunchedAction is the description of an active command or go routine.
type LaunchedAction struct {
	Name   string
	Caller string
	Time   time.Time
}

//
//-------------------------------------------------------------[ MAIN LOGGER ]--

// Log is a simple colored info and errors logger.
type Log struct {
	LogFmt     // extends the formater
	*LogLaunch // and exec commands.

	name    string // line prefix.
	isDebug bool   // active flood or not.
	out     LogOut // forwarder optional
}

// NewLog creates a logger with an optional forwarder.
//
// Warning, crossed references with LogLaunch.
func NewLog(out ...LogOut) *Log {
	log := &Log{LogLaunch: &LogLaunch{
		// quit: func() { os.Exit(1) },
		// routinesList: make(map[time.Time]string),
	}}
	log.LogLaunch.log = log
	if len(out) > 0 {
		log.out = out[0]
		logFmt, isFmt := out[0].(LogFmt)
		if isFmt {
			log.LogFmt = logFmt
		}
	}
	if log.LogFmt == nil {
		log.LogFmt = NewFmt()
	}
	return log
}

// NewRaw creates an uncolored logger, useful for tests.
//
// Warning, crossed references with LogLaunch.
func NewRaw(name string) *Log {
	log := &Log{name: name, LogLaunch: &LogLaunch{}}
	log.LogLaunch.log = log
	log.SetFmt(NewFmtRaw())
	return log
}

// SetName set the displayed and forwarded name for the logger.
func (l *Log) SetName(name string) Logger {
	l.name = name
	return l
}

// SetFmt set the displayed and forwarded name for the logger.
func (l *Log) SetFmt(logfmt LogFmt) Logger {
	l.LogFmt = logfmt
	return l
}

// SetLogOut connects the optional forwarder to the logger.
func (l *Log) SetLogOut(out LogOut) Logger {
	l.out = out
	return l
}

// LogOut returns the optional forwarder of the logger.
func (l *Log) LogOut() LogOut {
	return l.out
}

// SetDebug change the debug state of the logger.
// Only enable or disable messages send with the Debug command.
func (l *Log) SetDebug(debug bool) Logger {
	l.isDebug = debug
	return l
}

// GetDebug gets the debug state of the logger.
func (l *Log) GetDebug() bool {
	return l.isDebug
}

// Debug is to be used every time a useful step is reached in your module
// activity. It will display the flood to the user only when the debug flag is
// enabled.
func (l *Log) Debug(msg string, more ...any) {
	if l.GetDebug() {
		l.writeMsg(LevelDebug, msg, more...)
	}
}

// Debugf log a new debug message with arguments formatting.
func (l *Log) Debugf(title, format string, args ...any) {
	if l.GetDebug() {
		l.Debug(title, fmt.Sprintf(format, args...))
	}
}

// Info displays normal informations on the standard output, with the first param in green.
func (l *Log) Info(msg string, more ...any) {
	l.writeMsg(LevelInfo, msg, more...)
}

// Infof log a new info with arguments formatting.
func (l *Log) Infof(msg, format string, args ...any) {
	l.Info(msg, fmt.Sprintf(format, args...))
}

// DEV is like Info, but to be used by the dev for his temporary tests.
func (l *Log) DEV(msg string, more ...any) {
	l.writeMsg(LevelDEV, msg, more...)
}

// Warn test and log the error as warning type. Return true if an error was found.
func (l *Log) Warn(e error, args ...any) (fail bool) {
	return l.writeErr(e, LevelWarn, args...)
}

// Warnf log a new error with arguments formatting.
func (l *Log) Warnf(msg, format string, args ...any) {
	e := fmt.Errorf(format, args...)
	l.Warn(e, msg)
}

// NewWarn log a new warning.
func (l *Log) NewWarn(msg string, args ...any) {
	e := errors.New(fmt.Sprint(args...))
	l.Warn(e, msg)
}

// Err test and log the error as Error type. Return true if an error was found.
func (l *Log) Err(e error, args ...any) (fail bool) {
	return l.writeErr(e, LevelError, args...)
}

// NewErr log a new error.
func (l *Log) NewErr(msg string, args ...any) {
	e := errors.New(fmt.Sprint(args...))
	l.Err(e, msg)
}

// Errorf log a new error with arguments formatting.
func (l *Log) Errorf(msg, format string, args ...any) {
	e := fmt.Errorf(format, args...)
	l.Err(e, msg)
}

// Write forward the stream to the connected logger.
func (l *Log) Write(p []byte) (n int, err error) {
	l.out.Raw(l.name, string(p))
	// print(string(p))
	return len(p), nil
}

func (l *Log) writeMsg(level LogLevel, msg string, more ...any) {
	if l.out == nil {
		io.WriteString(os.Stdout, l.FormatMsg(level, l.name, msg, more...))
		return
	}
	l.out.Msg(level, l.name, msg, more...)
}

func (l *Log) writeErr(e error, level LogLevel, args ...any) (fail bool) {
	if e == nil {
		return false
	}

	// Use ln func to ensure spaces are added between args and remove new line.
	msg := strings.TrimSuffix(fmt.Sprintln(args...), "\n")

	if l.out == nil {
		io.WriteString(os.Stdout, l.FormatErr(e, level, l.name, msg))
		return true
	}

	l.out.Err(e, level, l.name, msg)
	return true
}

//
//--------------------------------------------------------[ EXECUTE COMMANDS ]--

// TODO: TO MOVE
// ExecShlex launch a command and log errors.
func ExecShlex(log Logger, cmdStr string, calls ...func(cmd *exec.Cmd)) error {
	cmd, e := log.ExecShlex(cmdStr)
	if e != nil {
		log.Err(e, "Launch command", "parse", cmdStr)
		return e
	}
	for _, call := range calls {
		call(cmd)
	}

	e = cmd.Start()
	if e != nil {
		log.Err(e, "Launch command", "start", cmdStr)
		return e
	}
	e = cmd.Wait()
	if e != nil {
		log.Err(e, "Launch command", "exec", cmdStr)
		return e
	}
	return nil
}

type LogLaunch struct {
	log      Logger
	routines slic.Sync[*LaunchedAction] // list of active go routines.
	// quit     func()                         // called after panic detected.
}

func (l *LogLaunch) ListRoutines() []LaunchedAction {
	acts := []LaunchedAction{}
	for _, r := range l.routines.List() {
		acts = append(acts, *r)
	}

	sort.Slice(acts, func(i, j int) bool { return acts[i].Time.Before(acts[j].Time) })
	return acts
}

// ExecShow run a command with output forwarded to console and wait.
func (l *LogLaunch) ExecShow(command string, args ...string) error {
	return l.ExecCmd(command, args...).Run()
}

// ExecAsync run a command with output forwarded to console but don't wait for its completion.
// Errors will be logged.
func (l *LogLaunch) ExecAsync(command string, args ...string) error {
	e := l.ExecCmd(command, args...).Start()
	l.log.Err(e, "execute failed "+command)
	return e
}

// ExecSync run a command with and grab the output to return it when finished.
func (l *LogLaunch) ExecSync(command string, args ...string) (string, error) {
	out, e := exec.Command(command, args...).CombinedOutput() // Output()
	return string(out), e
}

// ExecCmd provides a generic command with output forwarded to console.
func (l *LogLaunch) ExecCmd(command string, args ...string) *exec.Cmd {
	cmd := exec.Command(command, args...)

	if l.log.LogOut() != nil {
		cmd.Stdout = l.log.(io.Writer) // we have a special forwarder, so we will act as a writer to forward the data with a sender name.
		cmd.Stderr = l.log.(io.Writer) // TODO: need to split std and err streams.
	} else {
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
	}

	return cmd
}

// ExecShlex parse the command with shlex before returning an ExecCmd.
func (l *LogLaunch) ExecShlex(command string, args ...string) (*exec.Cmd, error) {
	cmds, e := shlex.Split(command)
	if l.log.Err(e, "parse command args", command) {
		return nil, e
	}
	command = cmds[0]
	args = append(cmds[1:], args...)
	l.log.Debug("launch", command, args)
	return l.ExecCmd(command, args...), nil
}

// PlaySound plays a sound file.
func (l *LogLaunch) PlaySound(soundFile string) error {
	if soundFile == "" {
		return ErrEmptyPath
	}

	cmd, e := testCommand("sound player", SoundPlayers)
	if e != nil {
		return e
	}
	cmd = append(cmd, soundFile)

	l.log.Debug("PlaySound", cmd)
	return l.ExecAsync(cmd[0], cmd[1:]...)
}

var SoundPlayers = [][]string{
	{"paplay", "--client-name=logr"}, // pulse
	{"aplay"},                        // alsa
	{"play"},                         // ?
}

func testCommand(name string, list [][]string) ([]string, error) {
	cmd := findCommand(list)
	if len(cmd) == 0 {
		progs := make([]string, len(list))
		for i, cmd := range list {
			progs[i] = cmd[0]
		}
		return nil, fmt.Errorf("%s, %w: %s", name, os.ErrNotExist, strings.Join(progs, " "))
	}
	return cmd, nil
}

func findCommand(list [][]string) []string {
	for _, cmd := range list {
		_, e := exec.LookPath(cmd[0])
		if e == nil {
			return cmd
		}
	}
	return nil
}

//
//-------------------------------------------------------------[ LOG HISTORY ]--

type feeder interface {
	Feed(string)
}

// History provides an history for the Log system.
type History struct {
	Fmt                 // extends the formater
	term  feeder        // terminal to forward (optional).
	msgs  []LogMsg      // list of messages.
	mutex sync.RWMutex  // list mutex.
	delay time.Duration // history duration.
}

// NewHistory creates a logging history with an optional forwarder.
func NewHistory(optionalFeeder ...feeder) *History {
	hist := &History{
		Fmt:   *NewFmt(),
		delay: 12 * time.Hour,
	}
	if len(optionalFeeder) > 0 {
		hist.SetTerminal(optionalFeeder[0])
	}
	return hist
}

// SetTerminal sets the optional terminal forwarder.
func (hist *History) SetTerminal(f feeder) {
	hist.term = f
}

// SetDelay sets how long messages are stored in history.
func (hist *History) SetDelay(d time.Duration) {
	hist.delay = d
}

// List returns the log messages saved.
func (hist *History) List() []LogMsg {
	hist.mutex.Lock()
	defer hist.mutex.Unlock()
	return hist.msgs
}

// Raw logs a raw data message.
func (hist *History) Raw(sender, msg string) {
	hist.newMsg(LogMsg{
		Text:   msg,
		Sender: sender})
}

// Msg logs a standard message.
func (hist *History) Msg(level LogLevel, sender, msg string, more ...any) {
	hist.newMsg(LogMsg{
		Text:   hist.Format(hist.LevelColor(level), sender, msg, more...),
		Sender: sender})
}

// Err logs an error message.
func (hist *History) Err(e error, level LogLevel, sender, msg string) {
	hist.newMsg(LogMsg{
		Text:   hist.FormatErr(e, level, sender, msg),
		Sender: sender})
}

// Write saves the log into his history and send it back to the default output.
// If a terminal is defined, it will have the data forwarded too.
func (hist *History) Write(p []byte) (n int, err error) {
	hist.newMsg(LogMsg{Text: string(p), Sender: "dock"})
	return len(p), nil
}

// save and display message.
func (hist *History) newMsg(msg LogMsg) {

	// Forward to standard output.
	io.WriteString(os.Stdout, msg.Text)

	// Display in the window if any.
	if hist.term != nil {
		hist.term.Feed(strings.Replace(msg.Text, "\n", "\r\n", -1))
	}

	// Save to history.
	msg.Time = time.Now()

	hist.mutex.Lock()
	defer hist.mutex.Unlock()

	hist.msgs = append(hist.msgs, msg)
	hist.msgs = hist.msgs[hist.removeOld():]
}

// return index of first valid message.
func (hist *History) removeOld() int {
	var lastindex int
	var datecomp = time.Now().Add(-hist.delay)
	for i, msg := range hist.msgs {
		if msg.Time.Before(datecomp) {
			lastindex = i + 1
			// println("to drop", msg.Text)
		} else {
			// if msg.Time > datecomp {
			return lastindex
		}
	}
	return 0
}

//
//-------------------------------------------------------------[ GO ROUTINES ]--

// GoAsync launch a go routine.
func (l *LogLaunch) GoAsync(name string, call func()) {
	_, caller, line, _ := runtime.Caller(1)
	act := &LaunchedAction{
		Name:   name,
		Caller: fmt.Sprintf(" %s:%d", caller, line),
		Time:   time.Now(),
	}

	l.routines.Append(act)
	go func() {
		call()
		l.routines.Remove(act)
	}()
}

// GoTry launch a secured go routine. Panic will be recovered and logged.
func (l *LogLaunch) GoTry(name string, call func()) {
	_, caller, line, _ := runtime.Caller(1)
	act := &LaunchedAction{
		Name:   name,
		Caller: fmt.Sprintf(" %s:%d", caller, line),
		Time:   time.Now(),
	}

	l.routines.Append(act)
	go func() {
		call()
		l.routines.Remove(act)
	}()
}
