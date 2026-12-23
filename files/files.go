// Package files provides helpers for filesystem operations, file I/O,
// JSON persistence and archive extraction.
//
// # FILESYSTEM
//
// [TestMkDir] creates a directory and its parent directories when needed.
// [IsExist] checks whether a path exists.
//
// [FileMode] and [DirMode] define the default permissions used for files
// and directories.
//
// # COPY
//
// [CopyFile] copies a file and applies the requested permissions.
// [CopyDir] recursively copies a directory and its contents.
//
// FILE I/O
//
// [Reader] opens a file and returns its reader, size and close function.
// The caller is responsible for calling the returned close function.
// An empty file returns [ErrEmptyFile].
//
// [Save] writes byte data to a file. The parent directory must already exist.
// Its optional permission argument defaults to [FileMode].
//
// [SetLastModif] writes the current date to a "last-modif" file.
//
// # JSON
//
// [Jsoner] provides JSON loading and saving for types implementing File() string.
// Call [Jsoner.Init] to set the file path.
// Loading a missing file is not an error; the object keeps its current values
// and can be saved later.
//
// # ARCHIVE EXTRACTION
//
// [UnTarGz] extracts regular files and directories from a gzip-compressed
// tar archive. Unsupported entry types are rejected.
//
// Archive extraction must remain confined to its destination directory.
// Do not use this function with untrusted archives until path traversal and
// symbolic-link protections are enforced.
//
// # FILER
//
// [Filer] abstracts a filesystem entry through its name, size and directory
// status. [Filers] is a collection of Filer entries.
//
// [Opener] reads directory entries. It is exposed as a variable so tests
// and custom filtering implementations can replace the filesystem access.
//
// [Dirs] returns the names of the subdirectories found at a given path.
//
// # SELF-LOADING
//
// [Selfer] defines the interface for objects that initialize and load
// their own configuration.
//
// [Init] initializes a configuration object, creates its file when missing,
// then loads its contents. Errors are blocking and logged.
//
// [MustInit] performs the same initialization but exits the program if it
// fails. Use it before starting the GTK run.
package files

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// FileMode defines the default rights when writing a new file.
	FileMode os.FileMode = 0o644

	// DirMode defines the default rights when creating a new dir.
	DirMode os.FileMode = 0o755
)

var ErrEmptyFile = errors.New("empty file")
var ErrEmptyPath = errors.New("empty path")

// TestMkDir creates a dir if needed.
func TestMkDir(path string, mode os.FileMode) error {
	if IsExist(path) {
		return nil
	}
	return os.MkdirAll(path, mode)
}

// StripExt returns a file name without its extension.
func StripExt(name string) string {
	return strings.TrimSuffix(name, filepath.Ext(name))
}

//
//--------------------------------------------------------------------[ COPY ]--

// CopyDir copies files recursively from source to destination dir.
func CopyDir(src, dest string) {
	VisitFile := func(fp string, fi os.FileInfo, err error) error {
		subdir := strings.TrimPrefix(fp, src)
		switch {
		case subdir == "", err != nil:

		case fi.IsDir():
			os.MkdirAll(dest+subdir, fi.Mode())

		default:
			// log.Err(
			CopyFile(fp, dest+subdir, fi.Mode())
		}
		return nil
	}

	filepath.Walk(src, VisitFile)
}

// CopyFile copies source file to destination.
func CopyFile(source string, dest string, mode os.FileMode) (e error) {
	reader, e := os.Open(source)
	if e != nil {
		return e
	}
	defer reader.Close()

	writer, e := os.Create(dest)
	if e != nil {
		return e
	}

	_, e = io.Copy(writer, reader)
	if e == nil {
		return errors.Join(os.Chmod(dest, mode), writer.Close())
	}
	return errors.Join(e, writer.Close())
}

// IsExist checks whether a file or directory exists.
// It returns false when the file or directory does not exist.
func IsExist(path string) bool {
	_, e := os.Stat(path)
	return e == nil || os.IsExist(e)
}

// Reader returns a Reader to the given file, with its size and close call.
func Reader(filePath string) (r io.Reader, size int64, close func() error, e error) {
	f, e := os.Open(filePath)
	if e != nil {
		return nil, 0, nil, e
	}

	rdr := bufio.NewReader(f)

	stat, e := f.Stat()
	if e != nil {
		f.Close()
		return nil, 0, nil, e
	}
	if stat.Size() == 0 {
		f.Close()
		return nil, 0, nil, ErrEmptyFile
	}
	return rdr, stat.Size(), f.Close, nil
}

//
//-------------------------------------------------------------------[ WRITE ]--

// Save write a file to disk at given location.
// Optional fileMode defaults to [FileMode].
func Save(path string, data []byte, modes ...os.FileMode) error {
	mode := FileMode
	if len(modes) > 0 {
		mode = modes[0]
	}

	// TODO: maybe use dedicated lib for this: https://github.com/google/renameio
	tmp := path + ".tmpRename"
	e := os.WriteFile(path, data, mode)
	if e != nil {
		return e
	}
	return os.Rename(tmp, path)
}

// SetLastModif save download date file for a package.
func SetLastModif(path ...string) error {
	lastmodif := filepath.Join(append(path, "last-modif")...)
	content := time.Now().Format("20060102")
	return Save(lastmodif, []byte(content), FileMode)
}

//
//-----------------------------------------------------------------[ JSONER ]--

// Jsoner defines a simple auto load/save data to json file.
type Jsoner[T interface{ File() string }] struct {
	file string // File location.
}

// Init sets the file path.
func (j *Jsoner[T]) Init(file string) {
	if j.file != "" { // Init already done.
		return
	}
	j.file = file
}

// Load loads data from file.
func (j *Jsoner[T]) Load(obj *T) error {
	sav := *j
	ptr := obj

	b, e := os.ReadFile(j.File())
	switch {
	case e != nil && !os.IsNotExist(e): // Fail for unknown reason.
		return e

	case e != nil: // Missing file, skip unmarshal. File will be created on save.
		e = nil

	default: // Success.
		e = json.Unmarshal(b, ptr)
	}

	*obj = *ptr // Force ptr value as object is recreated.
	*j = sav    // Force value of handler as it's set to blank by unmarshal.
	return e
}

// Save saves data to file. Ensure you have a valid dir.
func (j *Jsoner[T]) Save(obj *T) error {
	b, e := json.Marshal(obj)
	if e != nil {
		return fmt.Errorf("save file '%s' : %w", j.File(), e)
	}
	e = os.WriteFile(j.File(), b, FileMode)
	if e != nil {
		return fmt.Errorf("save file '%s' : %w", j.File(), e)
	}
	return nil
}

// File returns the config file path.
func (j Jsoner[T]) File() string { return j.file }

//
//------------------------------------------------------------------[ SELFER ]--

// Selfer provides auto load/save
type Selfer interface {
	Load() error
	Init(dispName, file string, defData []byte, dirMode fs.FileMode) (bool, error)
}

// Init will try to load config data from the file, and create it if missing.
// All errors are blocking and already logged.
func Init(cfg Selfer, file string, defalt []byte) error {
	if file == "" {
		return ErrEmptyPath
	}
	_, e := cfg.Init("cfani", file, defalt, DirMode)
	if e != nil {
		return e
	}
	e = cfg.Load()
	if e != nil {
		return e
	}
	return nil
}

// MustInit exits the program if [Init] fails. Use before the GTK run.
func MustInit(cfg Selfer, file string, defalt []byte) {
	e := Init(cfg, file, defalt)
	if e != nil {
		fmt.Println("init:", e)
		os.Exit(1)
	}
}

//
//--------------------------------------------------------------[ UNCOMPRESS ]--

// UnTarGz extracts a tar gz reader to disk at given location.
//
// thanks to github.com/verybluebot/tarinator-go.
func UnTarGz(topath string, source io.ReadCloser) error {
	defer source.Close()
	var e error
	source, e = gzip.NewReader(source)
	if e != nil {
		return e
	}

	tarBallReader := tar.NewReader(source)

	for {
		header, e := tarBallReader.Next()
		if e != nil {
			if e == io.EOF {
				break
			}
			return e
		}

		filename := filepath.Join(topath, header.Name)

		switch header.Typeflag {
		case tar.TypeDir:
			e = os.MkdirAll(filename, os.FileMode(header.Mode)) // or use 0755 if you prefer
			if e != nil {
				return e
			}

		case tar.TypeReg:
			writer, e := os.Create(filename)
			if e != nil {
				return e
			}

			io.Copy(writer, tarBallReader)

			e = os.Chmod(filename, os.FileMode(header.Mode))
			if e != nil {
				return e
			}

			writer.Close()
		default:
			return fmt.Errorf("Unable to untar type: %c in file %s", header.Typeflag, filename)
		}
	}
	return nil
}

//
//------------------------------------------------------[ DIRECTORY SCANNING ]--

type Logger interface {
	Debug(msg string, more ...any)
	Err(e error, msg ...any) (fail bool)
}

// FileInfo defines a file entry returned by [ParseDir].
type FileInfo struct {
	Title    string
	DirName  string
	Path     string
	Size     uint64
	FileDate time.Time
}

// ParseDirs returns the data to cache.
func ParseDirs(log Logger, extWhitelist []string, dirs ...string) ([]FileInfo, []error) {
	var list []FileInfo
	var errs []error
	for _, dir := range dirs {
		add, e := ParseDir(log, Opener, extWhitelist, dir, dir)
		list = append(list, add...)
		if e != nil {
			errs = append(errs, e)
		}
	}
	return list, errs
}

// ParseDir recursively scans currentPath and returns files matching
// extWhiteList. DirName is relative to sourcePath.
// Errors from nested directories are joined and returned with the
// successfully parsed entries.
func ParseDir(
	log Logger,
	open func(path string) (Filers, error),
	extWhiteList []string,
	sourcePath, currentPath string,
) ([]FileInfo, error) {
	files, e := open(currentPath)
	if e != nil {
		return nil, fmt.Errorf("scan dir %s: %w", currentPath, e)
	}

	dirName, e := filepath.Rel(sourcePath, currentPath)
	if e != nil {
		return nil, fmt.Errorf("relative path %s: %w", currentPath, e)
	}
	if dirName == "." {
		dirName = ""
	}

	var (
		list []FileInfo
		errs error
	)

	for _, file := range files {
		switch {
		case file.Name() == "." || file.Name() == "..":
			continue

		case file.IsDir():
			path := filepath.Join(currentPath, file.Name())
			items, e := ParseDir(log, open, extWhiteList, sourcePath, path)
			list = append(list, items...)
			if e != nil {
				errs = errors.Join(errs, e)
				log.Err(e, "scan dir", path)
			}

		case len(extWhiteList) > 0 && !matchExt(file.Name(), extWhiteList):
			log.Debug(
				"scan dir dropped file extension filtered",
				currentPath, file.Name(),
			)

		default:
			list = append(list, FileInfo{
				Title:    file.Name(),
				DirName:  dirName,
				Path:     currentPath,
				Size:     uint64(max(0, file.Size())),
				FileDate: file.ModTime(),
			})
		}
	}

	return list, errs
}

// Filer defines an abstracted file.
type Filer interface {
	Name() string
	Size() int64
	ModTime() time.Time
	IsDir() bool
}

type Filers []Filer

// Opener abstracts the fs interaction to allow testing the parser and filters.
// Public to allow testing and additional custom filtering.
var Opener = func(path string) (Filers, error) {
	dir, e := os.Open(path)
	if e != nil {
		return nil, e
	}

	files, e := dir.Readdir(-1)
	e = errors.Join(e, dir.Close())
	if e != nil {
		return nil, e
	}

	filers := make(Filers, len(files))
	for i, file := range files {
		filers[i] = file
	}
	return filers, nil
}

func matchExt(name string, whitelist []string) bool {
	if len(whitelist) == 0 {
		return true
	}

	ext := strings.TrimPrefix(filepath.Ext(name), ".")
	for _, allowed := range whitelist {
		if strings.EqualFold(ext, allowed) {
			return true
		}
	}
	return false
}
