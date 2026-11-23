package confini

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/cardok/golib/files"  // Files operations.
	"github.com/cardok/golib/valuer" // Converts interface value.
)

// OpenFile load data for the given full path to config file.
func OpenFile(filePath string) (*Conf, error) {
	c := New()
	e := c.OpenFile(filePath)
	if e != nil {
		return nil, e
	}
	return c, e
}

// OpenFile load data for the given full path to config file.
func (c *Conf) OpenFile(filePath string) error {
	e := c.SetFilePath(filePath)
	if e != nil {
		return e
	}

	e = c.Append(filePath)
	if e != nil {
		return e
	}

	c.VersionDetect()
	return nil
}

// FilePath returns the path to the config file.
func (c *Conf) FilePath() string { return c.filePath }

// SetFilePath sets the location of the file on disk.
// Ensures the file exists and get the file access rights to preserve them.
func (c *Conf) SetFilePath(filePath string) error {
	var e error
	filePath, e = filepath.Abs(filePath)
	if e != nil {
		return e
	}
	c.filePath = filePath

	fi, e := os.Stat(filePath)
	if e != nil {
		return e
	}
	c.fileMode = fi.Mode()

	return nil
}

func (c *Conf) Save() error {
	content, e := c.Bytes()
	if e != nil {
		return e
	}
	return files.Save(c.filePath, content, c.fileMode)
}

//
//--------------------------------------------------------[ READER / UPDATER ]--

// ConfReader gets data from a config file.
type ConfReader interface {
	// Key gets a [ConfKeyer].
	Key(group, key string) (ConfKeyer, error)

	// WithKey acts on a key if found.
	WithKey(group, key string, call func(ConfKeyer)) error

	// Get returns the value for the given group/key combo.
	Get(group, key string, v any) error

	// Valuer returns the valuer for the given group/key combo.
	Valuer(group, key string) valuer.Valuer

	// Range calls the given func for every group with its list of keys.
	Range(func(group string, keys []ConfKeyer))

	// UnmarshalGroup parse a config group to fill the ptr to struct provided.
	//
	// The group param must match a group in the file with the format [group]
	UnmarshalGroup(group string, v any, fieldKey FieldMatching) []error

	// Version returns the version. Use [Version.IsSet] to get the parsed state.
	Version() Version
}

// ConfUpdater updates data in a config file.
type ConfUpdater interface {
	ConfReader // Reader methods.

	// MarshalGroup fills the struct provided with data from the config.
	MarshalGroup(group string, value any, fieldKey FieldMatching) error

	// Set assigns the value for the group/key reference.
	Set(group, key string, value any) error
}

//
//---------------------------------------------------------------[ FILES ]--

// SetToFile gets a conf updater in read/write mode.
// Saves if no error is returned.
func SetToFile(filePath string, call func(ConfUpdater) error) error {
	cfg, e := OpenFile(filePath)
	if e != nil {
		return e
	}
	e = call(cfg)
	if e != nil {
		// closer.Close()
		return e
	}
	return cfg.Save()
}

// GetFromFile gets a conf updater in read only.
// Stops and returns on first call error.
func GetFromFile(filePath string, calls ...func(ConfReader) error) error {
	cfg, e := OpenFile(filePath)
	if e != nil {
		return e
	}
	for _, call := range calls {
		e = call(cfg)
		if e != nil {
			return e
		}
	}
	return nil
}

// UpdateFileKey udates one key in a configuration file.
func UpdateFileKey(filePath, group, key string, value any) error {
	return SetToFile(filePath, func(cfg ConfUpdater) error {
		return cfg.Set(group, key, value)
	})
}

// CreateOrUpgradeFile ensures there's an up to date config file to read.
// Better make a backup before.
func CreateOrUpgradeFile(filePath string, defData []byte, dirMode fs.FileMode) error {
	if !files.IsExist(filePath) { // Create file if missing.
		return CreateFile(filePath, []byte(defData), dirMode)
	}
	r, _, close, e := files.Reader(filePath)
	if e != nil {
		return e
	}
	defer close()
	return UpgradeFile(filePath, r, bytes.NewReader(defData))
}

// CreateFile creates a config file from a memory template.
// Can create dir as private as it could contain passwords.
func CreateFile(dest string, data []byte, dirMode fs.FileMode) error {
	dir := filepath.Dir(dest)
	if !files.IsExist(dir) { // Create dir if missing.
		e := os.MkdirAll(dir, dirMode)
		if e != nil {
			return fmt.Errorf("create dir %s: %w", dir, e)
		}
	}

	e := files.Save(dest, data, files.FileMode)
	if e != nil {
		return fmt.Errorf("create file %s: %w", dest, e)
	}
	return nil
}

// FileUpgrader reads and transfer values to a new config file.
// Can return no conf and no error if upgrade is not needed.
func FileUpgrader(configData, defData io.Reader) (*Conf, error) {
	old, e := Load(configData)
	if e != nil {
		return nil, e
	}

	nw, e := Load(defData)
	if e != nil {
		return nil, e
	}

	if !old.Version().IsSet() || !nw.Version().IsSet() {
		return nil, fmt.Errorf("file upgrade version missing: old '%s'  new '%s'", old.Version(), nw.Version())
	}

	equal, higher := old.Version().IsEqualOrHigher(nw.Version())
	if equal { // Nothing to do.
		return nil, nil
	}

	if !higher {
		return nil, fmt.Errorf("file upgrade lower version: old '%s'  new '%s'", old.Version(), nw.Version())
	}

	for _, sec := range nw.Sections() {
		group := sec.Name()
		for _, key := range sec.Keys() {
			if old.HasSection(group) && old.Section(group).HasKey(key.Name()) {
				nw.Set(group, key.Name(), old.Valuer(group, key.Name()).String())
			}
		}
	}
	return nw, nil
}

// UpgradeFile reads and transfer values to a new config file.
// Better make a backup before.
func UpgradeFile(filePath string, configData, defData io.Reader) error {
	nw, e := FileUpgrader(configData, defData)
	if e != nil {
		return e
	}
	if nw == nil { // Case equal. It's fine.
		return nil
	}

	// files.Save()
	// TODO get file mode to keep it.

	e = nw.SaveTo(filePath, files.FileMode)
	return e
}
