// Package appreport inspects the running process to collect runtime metrics,
// memory footprint, uptime, open file descriptors, and network connections.
//
// It lives in a dedicated sub-module to isolate its external dependency.
package appreport

import (
	"bufio"
	"bytes"
	"cmp"
	"fmt"
	"maps"
	"os"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/cardok/golib/logr"
	"github.com/cardok/golib/slic"

	"github.com/shirou/gopsutil/v4/process"
)

// Drop some of cgo counter startup flood. Delay in seconds.
const warmupDelay int64 = 4

var warmupCgoCount int64 // The counter after warmupDelay.

func init() {
	go time.AfterFunc(time.Duration(warmupDelay)*time.Second, func() {
		warmupCgoCount = runtime.NumCgoCall()
	})
}

//-----------------------------------------------------------------[ PROCESS ]--

// TmplProcess is a default Go text/template layout formatting a [Process] snapshot.
const TmplProcess = `<tt>  • Uptime               {{ .PsUptime | fmtTime }}
  • Go max procs         {{ .RunGoMaxProcs }}
  • Nb Threads           {{ .PsNumThreads }}
  • Go routines          {{ .RunNumGoroutine }}
  • Opened Files         {{ .PsOpenFilesCount  }}
{{ range .PsOpenFilesList }}        • {{ . }}
{{ end -}}
  • Connections          {{ .PsConnections }}
  • Mem: Go alloc        {{ .PsMemGoAlloc | fmtBytes }}
  • Mem: Go total        {{ .PsMemGoTotal | fmtBytes }}
  • Mem: Total used      {{ .PsMemUsed | fmtBytes }}
  • Avg c calls /s       {{ .RunAvgCgoCall }}</tt>`

// Process holds a point-in-time diagnostic snapshot of the current process,
// combining Go runtime statistics with OS-level metrics.
type Process struct {
	RunAvgCgoCall    uint
	RunGoMaxProcs    int
	RunNumGoroutine  int
	RunListRoutines  []logr.LaunchedAction
	PsUptime         time.Time
	PsMemUsed        uint64
	PsMemGoAlloc     uint64
	PsMemGoTotal     uint64
	PsNumThreads     int32
	PsOpenFilesCount int
	PsOpenFilesList  []string
	PsConnections    int
}

// NewProcess collects a fresh [Process] diagnostic snapshot for the current PID.
func NewProcess() Process {
	var memGo runtime.MemStats
	runtime.ReadMemStats(&memGo)

	errs := slic.Err()
	out := Process{
		PsMemGoAlloc:    memGo.Alloc,
		PsMemGoTotal:    memGo.Sys,
		RunGoMaxProcs:   runtime.GOMAXPROCS(0),
		RunNumGoroutine: runtime.NumGoroutine(),
	}

	psUptime, e := ProcessUptime()
	if e == nil {
		out.PsUptime = psUptime
		out.RunAvgCgoCall = uint(runtime.NumCgoCall()-warmupCgoCount) / uint(int64(ProcessUptimeToSeconds(psUptime))-warmupDelay)
	} else {
		errs.Append(e)
	}

	pid := os.Getpid()
	memTotal, e := ProcessMemory(pid)
	if e == nil {
		out.PsMemUsed = memTotal * 1024 // TotalRAM
	} else {
		errs.Append(e)
	}

	ps, e := process.NewProcess(int32(pid))
	if e != nil {
		errs.Append(e)
		fmt.Println("appreport process:", errs.Join())
		return out
	}

	psConnections, e := ps.Connections()
	if e == nil {
		out.PsConnections = len(psConnections)
	} else {
		errs.Append(e)
	}

	psNumThreads, e := ps.NumThreads()
	if e == nil {
		out.PsNumThreads = psNumThreads
	} else {
		errs.Append(e)
	}

	if len(*errs) > 0 {
		fmt.Println("appreport process:", errs.Join())
	}

	return out
}

// OpenedFiles lists open file descriptors for the current PID, grouping kernel
// objects (sockets, anon_inode, pipes, /dev, /proc, /sys/fs) by type and count,
// sorted by descending frequency.
func OpenedFiles() ([]debug.BuildSetting, error) {
	var list []debug.BuildSetting
	errs := slic.Err()
	pid := os.Getpid()
	ps, e := process.NewProcess(int32(pid))
	if e != nil {
		return nil, e
	}

	psOpenFiles, e := ps.OpenFiles()
	if e == nil {
		count := map[string]int{}
		for _, op := range psOpenFiles {
			switch {
			case strings.HasPrefix(op.Path, "socket:"):
				count["socket"]++
			case strings.HasPrefix(op.Path, "anon_inode:"):
				count["anon_inode"]++
			case strings.HasPrefix(op.Path, "/dev/"):
				count[op.Path]++
			case strings.HasPrefix(op.Path, "/proc/"):
				count[op.Path]++
			case strings.HasPrefix(op.Path, "/sys/fs"):
				count[op.Path]++
			case strings.HasPrefix(op.Path, "pipe:"):
				count["pipe"]++
			default:
				list = append(list, debug.BuildSetting{Key: op.Path, Value: "1"})
			}
		}
		keys := slices.Collect(maps.Keys(count))
		slices.SortFunc(keys, func(a, b string) int {
			delta := count[b] - count[a]
			if delta != 0 {
				return delta
			}
			return cmp.Compare(a, b)
		})
		for _, typ := range keys {
			list = append(list, debug.BuildSetting{Key: typ, Value: strconv.Itoa(count[typ])})
		}

	} else {
		errs.Append(e)
	}
	return list, errs.Join()
}

//
//----------------------------------------------------[ PROCESS MEM / UPTIME ]--

// https://stackoverflow.com/questions/31879817/golang-os-exec-realtime-memory-usage?rq=1
// by Didier Spezia

// ProcessMemory returns the Proportional Set Size (PSS) for pid in KiB by
// reading /proc/<pid>/smaps.
func ProcessMemory(pid int) (uint64, error) {

	f, err := os.Open(fmt.Sprintf("/proc/%d/smaps", pid))
	if err != nil {
		return 0, err
	}
	defer f.Close()

	res := uint64(0)
	pfx := []byte("Pss:")
	r := bufio.NewScanner(f)
	for r.Scan() {
		line := r.Bytes()
		if bytes.HasPrefix(line, pfx) {
			var size uint64
			_, err := fmt.Sscanf(string(line[4:]), "%d", &size)
			if err != nil {
				return 0, err
			}
			res += size
		}
	}
	if err := r.Err(); err != nil {
		return 0, err
	}

	return res, nil
}

// ProcessUptime returns the process creation timestamp for the current PID.
func ProcessUptime() (time.Time, error) {
	ps, e := process.NewProcess(int32(os.Getpid()))
	if e != nil {
		return time.Time{}, e
	}

	tmpUptime, e := ps.CreateTime()
	if e != nil {
		return time.Time{}, e
	}
	return time.Unix(tmpUptime/1000, 0), nil
}

// ProcessUptimeToSeconds returns the elapsed seconds since the process start time t.
func ProcessUptimeToSeconds(t time.Time) int {
	return -int(time.Until(t).Seconds())
}

// actives, _ := mainobj.ServiceList() // (all []string)
// load.Log.Info("services", actives)
// for t, l := range load.Log.ListRoutines() {
// 	load.Log.Info(l, time.Since(t).Seconds(), "seconds")
// }

//	for _, name := range actives { //  {
//		apps := mainobj.GetApplets(name)
//		for _, app := range apps {
//			for t, l := range app.Log().ListRoutines() {
//				load.Log.Info(l, time.Since(t).Seconds(), "seconds")
//			}
//		}
//	}

// routiner, ok := log.(interface{ ListRoutines() []logr.LaunchedAction })
// if ok {
// 	out.RunListRoutines = routiner.ListRoutines()
// }

// fmt.Println(strings.Join(psOpenFiles, "\n"))

// out.PsOpenFilesList,e=	OpenedFiles()
// } else {
// 	errs.Append(e)
// }

// errs.Append(e)
// return out
// fmt.Println(strings.Join(psOpenFiles, "\n"))
// out.PsOpenFilesCount = len(psOpenFiles)
// var files slic.E[string]

// var DepsInternal string
// var DepsManagedPrefix string

// RunWebServices   []string
// 	RunWebServices: websrv.Service.Active(),

// {{ with .RunWebServices }}Web Services         {{ . }}{{- end }}
