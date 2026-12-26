// Package versions collects, formats, and reports application, compiler, VCS,
// and dependency metadata embedded at build time via [runtime/debug.BuildInfo].
package versions

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/cardok/golib/slic"         // Slices.
	"github.com/cardok/golib/text/color"   // Colored text.
	"github.com/cardok/golib/text/tablist" // Format table.
)

var fields slic.E[debug.BuildSetting] // Known app infos.

// Info holds application and build metadata stamped at compile time (typically
// generated into a packageid.go file by a Makefile or build script).
type Info struct {
	AppVersion        string
	AppName           string
	AppID             string
	BuildMode         string
	BuildDate         string
	BuildVCSStashed   int
	BuildVCSEdited    int
	BuildVCSUntracked int
}

// Deps holds application dependencies gathered at build time.
type Deps struct {
	Internal      []string // Dependencies not marked as indirect in go.mod.
	ManagedPrefix []string // Dependencies declared as mandatory, or other (each project policy).
}

// Fields returns the registered application version settings appended with more.
func Fields(more ...debug.BuildSetting) slic.E[debug.BuildSetting] {
	return append(fields, more...)
}

// New creates a single [debug.BuildSetting] key-value entry.
func New(key, value string) debug.BuildSetting {
	return debug.BuildSetting{Key: key, Value: value}
}

// Init populates the package-level build settings list from info, embedded
// [debug.ReadBuildInfo], and optional extra entries.
func Init(info Info, list ...debug.BuildSetting) {
	bi, _ := debug.ReadBuildInfo()
	fields.Clear()
	fields.Append(FieldsBuild(NewBuild(info))...)
	fields.Append(Commit(info, bi)...)
	fields.Append(list...)
}

// FieldsBuild converts a [Build] summary into a slice of [debug.BuildSetting] pairs
// covering OS, compiler version, build mode, build date, tags, and CGo status.
func FieldsBuild(b Build) []debug.BuildSetting {
	var list slic.E[debug.BuildSetting]
	list.Append(
		New("OS", b.BuildOS),
		New("Compiler", b.BuildCompiler),
		New("Build Mode", b.BuildMode),
	)

	if b.BuildDate != "" {
		list.Append(New("Build Date", b.BuildDate))
	}

	addNonZero(&list, "Build Tags", b.BuildBuildTags)
	if b.BuildCgoEnabled {
		list.Append(New("CGO Enabled", "yes"))
	}

	// fields.Append(
	// 	New("Module Version", bi.Main.Version),
	// 	New("Module CheckSum", bi.Main.Sum),
	// )
	return list
}

// Commit extracts VCS revision, commit timestamp, dirty state, working tree
// file counts, and external dependency count from info and bi.
func Commit(info Info, bi *debug.BuildInfo, internal ...string) []debug.BuildSetting {
	var list slic.E[debug.BuildSetting]

	list.Append(New("Code Path", bi.Main.Path)) // module path
	addBuildInfo(bi, &list, "vcs.revision", "Commit ID")

	buildDate, e := time.Parse(time.RFC3339, buildInfo(bi, "vcs.time"))
	if e == nil {
		list.Append(New("Commit Date", buildDate.Format("2006-01-02 15:04")))
	}

	addBuildInfo(bi, &list, "vcs.modified", "VCS Modified")
	addNonZero(&list, "Files Stashed", strconv.Itoa(info.BuildVCSStashed))
	addNonZero(&list, "Files Edited", strconv.Itoa(info.BuildVCSEdited))
	addNonZero(&list, "Files Untracked", strconv.Itoa(info.BuildVCSUntracked))
	list.Append(DepsExternal(bi.Deps, internal...))

	return list
}

// Deps filters out modules matching internal path prefixes and returns the
// remaining external dependency count as a [debug.BuildSetting].
func DepsExternal(deps []*debug.Module, internal ...string) debug.BuildSetting {
	dmPath := func(dm *debug.Module) string { return dm.Path }
	extDeps := slic.Filter(deps, slic.FilterPrefix(dmPath, internal...))

	return New("Go Deps Count", strconv.Itoa(len(extDeps)))
}

//
//-------------------------------------------------------------------[ PRINT ]--

// Colored renders one or more [debug.BuildSetting] groups as an ANSI-colored
// two-column console table separated by horizontal rules.
func Colored(listfields ...[]debug.BuildSetting) string {
	lf := tablist.NewFormater(
		tablist.NewColLeft(0, ""),
		tablist.NewColLeft(0, ""),
	)

	for i, fields := range listfields {
		if i > 0 {
			lf.AddSeparator()
		}
		for _, field := range fields {
			lf.AddLine().
				Colored(0, color.FgGreen, field.Key).
				Set(1, field.Value)
		}
	}
	return lf.Sprint()
}

//
//-------------------------------------------------------------------[ BUILD ]--

// Build holds structured compiler, OS, VCS, and working-tree metrics extracted
// from [Info] and [debug.ReadBuildInfo].
type Build struct {
	BuildCompiler       string
	BuildOS             string
	BuildMode           string
	BuildDate           string
	BuildCommitID       string
	BuildCommitDate     string
	BuildCodePath       string
	BuildBuildTags      string
	BuildCgoEnabled     bool
	BuildFilesStashed   int
	BuildFilesEdited    int
	BuildFilesUntracked int
}

// NewBuild constructs a [Build] snapshot by combining [Info] with embedded
// [debug.ReadBuildInfo] settings.
func NewBuild(info Info) Build {
	bi, _ := debug.ReadBuildInfo()

	commitDate := ""
	vcsDate, e := time.Parse(time.RFC3339, buildInfo(bi, "vcs.time"))
	if e == nil {
		commitDate = vcsDate.Format("2006-01-02 15:04")
	}

	cgostr := ""
	setBuildInfo(bi, &cgostr, "CGO_ENABLED")

	b := Build{
		BuildOS:             fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH),
		BuildCompiler:       bi.GoVersion,
		BuildMode:           info.BuildMode,
		BuildDate:           info.BuildDate,
		BuildCommitDate:     commitDate,
		BuildCodePath:       bi.Main.Path,
		BuildCgoEnabled:     cgostr == "1",
		BuildFilesStashed:   info.BuildVCSStashed,
		BuildFilesEdited:    info.BuildVCSEdited,
		BuildFilesUntracked: info.BuildVCSUntracked,
	}
	setBuildInfo(bi, &b.BuildBuildTags, "-tags")
	setBuildInfo(bi, &b.BuildCommitID, "Commit ID")
	return b
}

func setBuildInfo(bi *debug.BuildInfo, ptr *string, key string) {
	value := buildInfo(bi, key)
	if value != "0" {
		*ptr = value
	}
}

//-------------------------------------------------------------------[ BUILD ]--

const TmplBuild = `<tt>  • Compiler             {{ .BuildCompiler }}
  • OS                         {{ .BuildOS }}
{{ with           .BuildMode }}  • BuildMode            {{ . }}{{- end -}}
{{ with           .BuildDate }}  • Date                 {{ . }}{{- end -}}
{{ with     .BuildCommitDate }}  • Commit Date          {{ . }}{{- end -}}
{{ with        .BuildCommitID}}  • CommitID             {{ . }}{{- end -}}
{{ with   .BuildFilesStashed }}  • Files Stashed        {{ . }}{{- end -}}
{{ with    .BuildFilesEdited }}  • Files Edited         {{ . }}{{- end -}}
{{ with .BuildFilesUntracked }}  • Files Untracked      {{ . }}{{- end -}}
{{ with       .BuildCodePath }}  • Code Path            {{ . }}{{- end -}}
{{ with      .BuildBuildTags }}  • Build Tags           {{ . }}{{- end }}</tt>`

//
//--------------------------------------------------------------------[ DEPS ]--

func SplitDeps(info Info, deps Deps) (indirect, external, managed, local []*debug.Module) {
	bi, ok := debug.ReadBuildInfo()
	if !ok || bi == nil {
		return nil, nil, nil, nil
	}

	site, org, _ := strings.Cut(bi.Main.Path, "/")
	org, _, _ = strings.Cut(org, "/")
	org = site + "/" + org

	direct, indirect := slic.Split(bi.Deps, func(mod *debug.Module) bool {
		return slices.Contains(deps.Internal, mod.Path)
	})

	local, external = slic.Split(direct, func(mod *debug.Module) bool {
		return strings.HasPrefix(mod.Path, org)
	})

	managed, external = slic.Split(external, func(mod *debug.Module) bool {
		for _, prefix := range deps.ManagedPrefix {
			if strings.HasPrefix(mod.Path, prefix) {
				return true
			}
		}
		return false
	})
	return indirect, external, managed, local
}

//
//-----------------------------------------------------------------[ HELPERS ]--

func buildInfo(bi *debug.BuildInfo, key string) string {
	for _, bs := range bi.Settings {
		if bs.Key == key {
			return bs.Value
		}
	}
	return ""
}

func addNonZero(list *slic.E[debug.BuildSetting], label, value string) {
	if value != "" && value != "0" {
		list.Append(New(label, value))
	}
}

func addBuildInfo(bi *debug.BuildInfo, list *slic.E[debug.BuildSetting], key, label string) {
	addNonZero(list, label, buildInfo(bi, key))
}
