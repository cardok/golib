package logr_test

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/cardok/golib/logr"
)

func NewTestLogger(hist logr.LogOut) *logr.Log {
	logger := logr.NewLog(hist)
	logger.SetName("test") // displayed prefix

	logger.SetTimeFormat("")     // no time for tests.
	logger.SetColorName(nocolor) // and no color.
	logger.SetColorInfo(nocolor)
	logger.SetColorDebug(nocolor)
	logger.SetColorDEV(nocolor)
	logger.SetColorWarn(nocolor)
	logger.SetColorError(nocolor)
	return logger
}

func nocolor(str string) string { return str }

// Example of a very common case of chained tests in go:
func Example() {
	logger := NewTestLogger(logr.Logs) // The logger with its common history.

	testChain := func(isErrGet, isErrParse, isErrUse bool) error {
		data, e := GetSomeData(isErrGet)
		if logger.Err(e, "Get data") { // when we need to keep or forward the error.
			return e
		}

		parsed, e := ParseMyData(data, isErrParse)
		logger.Err(e, "Parse data", "(don't block)") // when we just want to output it.

		result, e := UseData(parsed, isErrParse, isErrUse)
		if logger.Err(e, "Use data") { // used as a simple test.
			return e
		}
		logger.Info("Data used", result)
		return nil
	}

	for _, test := range []struct {
		isErrGet, isErrParse, isErrUse bool
	}{
		{true, false, false},
		{false, true, false},
		{false, false, true},
		{false, false, false},
	} {
		testChain(test.isErrGet, test.isErrParse, test.isErrUse)
	}

	// Output:
	// test [error] Get data : get fail
	// test [error] Parse data (don't block) : parse fail
	// test [Data used] have half data
	// test [error] Use data : use fail
	// test [Data used] everything is fine
}

//
//---------------------------------------------------------------[ MOCK DATA ]--

func GetSomeData(isErrGet bool) (string, error) {
	if isErrGet {
		return "", errors.New("get fail")
	}
	return "get success", nil
}

func ParseMyData(data string, isErrParse bool) (string, error) {
	if isErrParse {
		return "", errors.New("parse fail")
	}
	return "parse success", nil
}

func UseData(parsed string, isErrParse, isErrUse bool) (string, error) {
	if isErrUse {
		return "", errors.New("use fail")
	}
	if isErrParse {
		return "have half data", nil
	}
	return "everything is fine", nil
}

//
//-----------------------------------------------------------[ MORE EXAMPLES ]--

// ExampleMore shows more usage of the logger.
func Example_more() {
	logger := NewTestLogger(logr.Logs)
	logger.SetLogOut(logr.Logs)

	prevSize := len(logger.LogOut().List())
	printDebug(logger)

	logger.SetName("")
	logger.DEV("printed", len(logger.LogOut().List())-prevSize)
	// Output:
	// test [Info] with 3 args
	// test [Infof] with 1
	// test [DEV] for temp reports
	// test [warning] Warn : err_msg
	// test [warning] Warnf : msg
	// test [warning] NewWarn : msg
	// test [error] Err : err_msg
	// test [error] Errorf : msg
	// test [error] NewErr : msg
	// test [Debug] visible because true
	// test [Debugf] (*logr.Log).Debugf use fmt to format
	// [printed] 11
}

// ExampleNoHist tests the logger without history.
func Example_noHist() {
	logger := NewTestLogger(nil)
	printDebug(logger)
	// Output:
	// test [Info] with 3 args
	// test [Infof] with 1
	// test [DEV] for temp reports
	// test [warning] Warn : err_msg
	// test [warning] Warnf : msg
	// test [warning] NewWarn : msg
	// test [error] Err : err_msg
	// test [error] Errorf : msg
	// test [error] NewErr : msg
	// test [Debug] visible because true
	// test [Debugf] (*logr.Log).Debugf use fmt to format
}

func printDebug(logger *logr.Log) {
	logger.Info("Info", "with", 3, "args")
	logger.Infof("Infof", "with %d", 1)
	logger.DEV("DEV", "for temp reports")

	e := errors.New("err_msg")
	logger.Warn(e, "Warn")
	logger.Warnf("Warnf", "msg")
	logger.NewWarn("NewWarn", "msg")
	logger.Err(e, "Err")
	logger.Errorf("Errorf", "msg")
	logger.NewErr("NewErr", "msg")

	logger.SetDebug(true)
	logger.Debug("Debug", "visible because", logger.GetDebug())
	logger.Debugf("Debugf", "(%T).Debugf use %s to format", logger, "fmt")
	logger.SetDebug(false)
	logger.Debug("Debug", "hidden")
	logger.Debugf("Debugf", "also")
}

// ExampleForwardTerm tests the logger with a custom terminal.
func Example_forwardTerm() {
	var term mockFeeder
	logger := NewTestLogger(logr.NewHistory(&term))

	logger.Info("double")
	hist := logger.LogOut().(*logr.History)
	hist.SetTerminal(&term)

	hist.SetDelay(time.Millisecond)     // Set history to one millisec.
	<-time.After(50 * time.Millisecond) // Now our next message should clear the history.

	logger.Info("spam")
	hist.Write([]byte("hist.Write\n")) // to all buffers (stdout, hist and term)

	fmt.Println("in history:")
	fmt.Println("history size", len(hist.List()))
	for _, msg := range hist.List() { // print history.
		fmt.Print(msg.Text)
	}

	fmt.Println("in buffer:")
	fmt.Print(strings.Replace(string(term), "\r\n", "\n", -1)) // But the other buffer has everything.

	// Output:
	// test [double]
	// test [spam]
	// hist.Write
	// in history:
	// history size 2
	// test [spam]
	// hist.Write
	// in buffer:
	// test [double]
	// test [spam]
	// hist.Write
}

// ExampleAsync tests async calls and routines list.
func Example_async() {
	log := NewTestLogger(nil)
	log.GoAsync("timeWait", func() { time.Sleep(time.Second / 10) })
	routs := log.ListRoutines()
	for _, rout := range routs {
		file, _, _ := strings.Cut(filepath.Base(rout.Caller), ":") // Just keep file name from caller.
		fmt.Printf("Name:%s Caller:%s", rout.Name, file)
	}

	// Output:
	// Name:timeWait Caller:logr_test.go
}

type mockFeeder string

func (m *mockFeeder) Feed(str string) { *m += mockFeeder(str) }

// ExampleExec shows all exec modes available from the logger.
func Example_exec() {
	logger := NewTestLogger(nil)
	e := logger.ExecCmd("echo", "ExecCmd", "done").Run()
	if logger.Err(e, "ExecCmd") {
		return
	}

	logger = NewTestLogger(logr.Logs)
	e = logger.ExecCmd("echo", "ExecCmd", "term").Run()
	if logger.Err(e, "ExecCmd") {
		return
	}

	e = logger.ExecShow("echo", "ExecShow", "done")
	if logger.Err(e, "ExecShow") {
		return
	}

	result, e := logger.ExecSync("echo", "ExecSync", "done")
	if logger.Err(e, "ExecSync") {
		return
	}
	fmt.Print(result)

	cmd, e := logger.ExecShlex(`echo "ExecShlex done"`)
	if logger.Err(e, "ExecShlex") {
		return
	}
	e = cmd.Run()
	if logger.Err(e, "ExecShlex") {
		return
	}

	e = logger.PlaySound("/usr/share/cairo-dock/plug-ins/Sound-Effects/on-click.wav")
	if logger.Err(e, "PlaySound") {
		return
	}

	// error paths
	logger.ExecShlex("bad ExecShlex \" ")
	logger.SetTimeFormat(" ")
	logger.FormatMsg(logr.LevelUnknown, "sender", "msg")

	// defer logger.Recover() // recover unused path

	// async last
	e = logger.ExecAsync("echo", "ExecAsync", "done")
	if logger.Err(e, "ExecAsync") {
		return
	}

	<-time.After(time.Second) // wait async

	// Output:
	// ExecCmd done
	// ExecCmd term
	// ExecShow done
	// ExecSync done
	// ExecShlex done
	// test [error] parse command args bad ExecShlex "  : EOF found when expecting closing quote
	// ExecAsync done
}
