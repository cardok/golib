/*
Package confini provides INI configuration parsing, reflection-based struct
mapping, generic value access, semantic versioning, and file persistence.

It is designed to handle both simple configuration files and complex
application configurations, allowing multiple structs to share INI groups
and custom field parsing and mapping strategies.

## Struct Unmarshaling and Mapping

[Conf.Unmarshal] loads INI data into a two-level struct hierarchy:

  - Top-level struct fields represent INI groups and must be tagged with
    `group:"GROUP_NAME"`.
  - Nested struct fields represent INI keys and are matched using their
    Go field names or `conf:"KEY_NAME"` tags.
  - Multiple top-level fields can target the same INI group, allowing
    configuration structs to be composed and reused.
  - Nested structs must be structs, not pointers.

Field matching is controlled by a [FieldMatching] strategy:

  - [MatchTagOrField]: Checks the `conf` tag first, falling back to the
    Go field name. Default for LoadParseFile.
  - [MatchTag]: Uses the `conf` tag exclusively.
  - [MatchField]: Uses the exported Go field name exclusively.

Use `conf:"-"` to exclude a field from matching.

## Supported Types

The [Allowed] type constraint defines the types supported by generic value
access and standard field unmarshaling.

Supported types include:

  - Scalars: bool, int, uint, float64, string.
  - Bytes: []byte.
  - Slices: []bool, []int, []float64, []string.

All supported types accept user-defined types with matching underlying
types.

Slice values use semicolons (;) as separators, following the GTK keyfile
convention.

String and []byte fields support a `default:"VALUE"` tag, which provides
a fallback value when the corresponding INI key is empty.

## Custom Field Unmarshaling

Custom field parsing can be hooked through [Conf.SetUnmarshalFieldFunc].

The custom callback runs before standard field parsing and receives:

  - The destination reflect.Value.
  - The source *ini.Key.
  - The INI group and key names.
  - The destination field's reflect.StructTag.

Returning true indicates that the field has been handled. Returning false
allows standard field parsing to continue.

This mechanism can also override standard parsing for otherwise supported
types.

## Group Operations

Individual INI groups can be accessed directly using:

  - [Conf.UnmarshalGroup]: Parses a group into a struct.
  - [Conf.MarshalGroup]: Writes a struct into a group.

These operations use a [FieldMatching] strategy, just like the main
unmarshaling and marshaling operations.

## Direct Key Access and Iteration

[ConfReader] and [ConfUpdater] provide interfaces for reading and modifying
configuration data.

Key access:

  - [Conf.Get] reads a key into a destination value.
  - [Conf.Set] writes a value to a group/key pair.
  - [Value][T Allowed] extracts a typed value directly.
  - [Conf.Key] retrieves key metadata through ConfKeyer.
  - [Conf.WithKey] executes a callback when the requested key exists.
  - [Conf.Valuer] provides access to the underlying value representation.

Traversal:

  - [Conf.Range] iterates over all groups and their associated keys.

[ConfKeyer] provides access to key names, values and comments.

## Comments and Metadata

Configuration keys can carry associated comments and metadata.

The supported INI format preserves key comments as displayed labels,
including optional Cairo-Dock widget types and options.

[ConfKeyer] exposes comment access and modification through [ConfKeyer.Comment] and
[ConfKeyer.SetComment].

## Semantic Versioning

Configuration files support a semantic version header formatted as:

	#0.0.0\n\n

VersionDetect extracts and tracks the configuration version through
[ParseVersion].

The [Version] interface provides version inspection, comparison, parsing
and modification.

Upgrade levels are represented by:

  - [UpgradeMicro]: Increments the micro component.
  - [UpgradeMinor]: Increments the minor component and resets micro.
  - [UpgradeMajor]: Increments the major component and resets minor and micro.

## Configuration Migration

Configuration migration transfers existing values from an older
configuration into a new template.

[FileUpgrader] performs the migration in memory:

  - Loads the old configuration and new template.
  - Validates that both configurations have valid versions.
  - Skips migration when the versions are equal.
  - Rejects migrations to a lower version.
  - Transfers existing values for keys present in both configurations.

[UpgradeFile] performs the same operation and saves the resulting
configuration to disk.

[CreateOrUpgradeFile] ensures that a configuration file exists and is
up to date, creating it when missing or migrating it when necessary.

A backup is recommended before performing an upgrade.

## File Storage and Lifecycle

Configuration data can be created from several source types through New:

  - string
  - []byte
  - io.ReadCloser
  - io.Reader

[Conf.Bytes] returns the serialized configuration data.

File operations include:

  - [CreateFile]: Creates a configuration file from template bytes,
    automatically creating missing parent directories.
  - [OpenFile]: Loads a configuration from disk and initializes version
    tracking.
  - [GetFromFile]: Opens a configuration in read-only mode and executes
    one or more callbacks.
  - [SetToFile]: Opens a configuration in read/write mode and saves it
    when the callback completes without error.
  - [UpdateFileKey]: Updates a single key directly on disk.

File creation accepts directory permissions, allowing configuration
directories to be created with restricted access when needed.

## Error Handling

Non-fatal unmarshaling, type conversion and reflection errors are
accumulated in Conf.Errors.

Unmarshaling can continue after individual field errors, allowing multiple
problems to be collected during a single operation.

File operations return errors directly and stop when an operation fails.

## Interfaces

[ConfReader] exposes read-only configuration operations.

[ConfUpdater] embeds [ConfReader] and adds write operations, allowing
functions to accept the minimum required configuration interface.

## Struct example.

	type Config struct {
		DB            `group:"DB"`       // For file section: [DB]
		Template      `group:"Template"` // Different group/sections.
		svcHello.Conf `group:"Service"`
		svcBye.Conf   `group:"Service"`  // Can rematch the same group.
		OtherData     `group:"Service"`  // Many times.
	}

	type DB struct {
		NoTag    int                      // Match by name.
		WithTag  string `conf:"keyName"`  // Match by tag. Useful for lowercase keys.
		Ignored  bool   `conf:"-"`        // Not matched on any [FieldMatching].
		Default  string `default:"value"` //
	}

## HANDLER

[Handler] provides a reusable INI configuration loader and saver for
application settings.

[Configer] defines the configuration interface required by Handler.
It provides access to the logger and configuration file path.

[Handler.Init] creates the configuration file when missing, upgrades it
when necessary, and initializes the handler. Its boolean return indicates
whether loading is needed.

[Handler.Load] loads the configuration into the supplied object using
the requested [FieldMatching] strategy. It restores the handler state
after unmarshalling.

## Collection & DB Persistence (LoadSlice / SaveSlice)

[LoadSlice] and [SaveSlice] treat an INI file as a lightweight record store, where each section
header represents a unique record key/title and section key-value pairs map to struct fields.

  - LoadSlice[T](path, matcher, toGroup) unmarshals all sections into a slice of *T,
    invoking toGroup(*T, groupName) to bind the section header to each instance.
  - SaveSlice[T](path, matcher, toTitle, items...) serializes a collection of T items
    into INI sections, calling toTitle(item) to extract each section header.

## Implementation Notes

The underlying INI parser collects global comments and associates them
with the first group found.

The configuration version is extracted from the header comment and
restored when the file is generated.

[FileUpgrader] can return a nil configuration and nil error when no
migration is required.

File operations can optionally use mutex-based synchronization to
serialize access when configured.

Some behaviors and compatibility features originate from the Cairo-Dock
configuration system and are retained for application configuration
migration and metadata handling.

## TODO

- fix [MatchField] ignoring '-' tag.
- change tag to confini? with option similar to pagse to change.
- fix special output format, or warn about. Add options to restore dock format (or just auto on versioned is fine?)
maybe just a separator line only when there is an associated comment.
- update custom go-ini lib. Try to merge options in core.

- default tag on all types.
- iter.Seq2 group:key.
- reintegrate Duration type as int seconds for tickers (and Template?)
- Allowed += ~float32 ~[]float32  ~[]uint
- Option for the main struct to be renewed on every call to ensure it contains only new data from the source, so other fields, if any, are to be saved/reapplied on each Unmarshal call.
- remove constraint: "Nested structs must be structs, not pointers." and more depth parsing, to be more flexible

### LATER:

**JSON Key Encoding (`confjson` Tag ?)**

Complex struct fields (such as maps, nested structs, or arbitrary slices) can be
transparently serialized as JSON strings within INI key values by specifying the
`confjson:"KEY_NAME"` struct tag.

Alternative : auto (de)compress all slice/map/struct at key level.
*/
package confini

//go:generate sh -c "command -v gomarkdoc >/dev/null && gomarkdoc -o README.md . || go doc -all . > README.md"

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"reflect"
	"runtime"
	"strconv"
	"strings"

	"github.com/cardok/golib/files"  // Files operations.
	"github.com/cardok/golib/slic"   // Slices.
	"github.com/cardok/golib/valuer" // Converts interface value.

	"github.com/cardok/go-ini" // Ini config parser.
)

// Allowed defines types usable with the config parser.
type Allowed interface {
	~bool | ~int | ~uint | ~float64 | ~string | ~[]byte |
		~[]bool | ~[]int | ~[]float64 | ~[]string
}

// Errors and format.
var (
	ErrBadFormat       = errors.New("bad format")
	ErrBadType         = errors.New("bad type")
	ErrNoData          = errors.New("missing data")
	ErrTypeUnknown     = errors.New("type unknown")
	ErrVersionNotFound = errors.New("version not found")
	FmtBadType         = "%w: %T is not assignable to %T"
)

// Default ini parser loader options.
var (
	IniLoadOptions = ini.LoadOptions{IgnoreInlineComment: true} // don't parse # and ; in keys as comments.
)

// Set ini parser formater options.
func init() {
	// ini.PrettyFormat = false   // Don't try to align equal signs.*
	// ini.PrettySectionLines = 2 // Lines before sections.
	// ini.CommentPrefix = ""     // No indent in front of comments.

	ini.PrettyFormat = false
	ini.PrettyField = false
}

// ConfKeyer defines a config key interaction.
type ConfKeyer interface {
	Name() string
	Get(any) error
	Set(any) error
	Sprint() string // Returns the value as string.
	Comment() string
	SetComment(string)

	// TODO: REMOVE
	valuer.Valuer
}

//
//--------------------------------------------------------------[ MATCH KEYS ]--

// FieldMatching is method to match config key name and struct field.
type FieldMatching func(reflect.StructField) string

// MatchField is a [FieldMatching] test that matches by field name.
func MatchField(struc reflect.StructField) string {
	return struc.Name
}

// MatchTag is a [FieldMatching] test that matches by struct tag if defined.
func MatchTag(struc reflect.StructField) string {
	return struc.Tag.Get("conf")
}

// MatchTagOrField is a [FieldMatching] test that matches by struct tag if defined,
// otherwise use field name.
func MatchTagOrField(struc reflect.StructField) string {
	tag := struc.Tag.Get("conf")
	if tag != "" {
		return tag // Got tag, use it.
	}
	return struc.Name // Else, use name.
}

//
//--------------------------------------------------------------------[ TODO MOVE ]--

func keyValues[T any](v ...T) string {
	strs := make([]string, len(v))
	for i, tmp := range v {
		strs[i] = fmt.Sprint(tmp)
	}
	return strings.Join(strs, ";")
}

//
//--------------------------------------------------------------------[ CONF ]--

// Conf file unmarshall. Parsing errors will be stacked in the Errors field.
type Conf struct {
	*ini.File // Extends the real config.

	vers   Version
	Errors []error

	funcUnmarshalField func(elem reflect.Value, ck *ini.Key, group, key string, tag reflect.StructTag) bool

	filePath string      // Full path to config file.
	fileMode os.FileMode // File access rights.
}

// New creates a new empty Config parser.
func New() *Conf {
	return &Conf{
		File:     ini.Empty(IniLoadOptions),
		vers:     NewVersion(),
		fileMode: files.FileMode,
	}
}

type Source interface {
	string | []byte
	io.ReadCloser
	io.Reader
}

// Load loads data from sources of type: string, []byte, [io.ReadCloser], [io.Reader]
func Load(sources ...any) (*Conf, error) {
	c := New()
	e := c.Load(sources...)
	if e != nil {
		return nil, e
	}
	return c, e
}

// LoadParseFile loads a config file and parse data. Will create or upgrade if needed.
func LoadParseFile(data any, filePath string, defData []byte, dirMode fs.FileMode, fieldKey FieldMatching) (*Conf, error) {
	e := CreateOrUpgradeFile(filePath, defData, dirMode) // Create file if needed.
	if e != nil {
		return nil, e
	}
	cfg, e := OpenFile(filePath)
	if e != nil {
		return nil, e
	}
	errs := slic.Errs(cfg.Unmarshal(data, fieldKey))
	return cfg, errs.Join()
}

// Load loads data from sources of type: string, []byte, [io.ReadCloser], [io.Reader].
func (c *Conf) Load(sources ...any) error {
	if len(sources) == 0 {
		return nil
	}
	for i, s := range sources {
		switch casted := s.(type) {
		case string: // Recast string since the loader considers them as file paths.
			sources[i] = []byte(casted)
		}
	}
	e := c.File.Append(sources[0], sources[1:]...)
	c.VersionDetect()
	return e
}

// TestErr adds the error to the list if it's not nil.
func (c *Conf) TestErr(e error, group, key, msg string, args ...any) bool {
	if e == nil {
		return false
	}
	args = append([]any{group, key, msg, e}, args...)
	c.Errors = append(c.Errors, fmt.Errorf("confini: %s / %s -- %s: %w", args...))
	return true
}

// GroupNames returns list of group names.
func (c *Conf) GroupNames() []string {
	return c.File.SectionStrings()
}

// Range calls the given func for every group with its list of keys.
func (c *Conf) Range(call func(group string, keys []ConfKeyer)) {
	for _, group := range c.GroupNames() {
		var keys []ConfKeyer
		for _, key := range c.Section(group).Keys() {
			keys = append(keys, NewConfKeyer(key, c.Valuer(group, key.Name())))
		}
		call(group, keys)
	}
}

func (c *Conf) Key(group, key string) (ConfKeyer, error) {
	sect, e := c.File.GetSection(group)
	if e != nil {
		return nil, e
	}
	ck, e := sect.GetKey(key)
	if e != nil {
		return nil, e
	}
	return NewConfKeyer(ck, c.Valuer(group, key)), nil
}

func (c *Conf) WithKey(group, key string, call func(ConfKeyer)) error {
	ck, e := c.Key(group, key)
	if e == nil {
		call(ck)
	}
	return e
}

func (c *Conf) Bytes() ([]byte, error) {
	buf := bytes.NewBuffer(nil)
	_, e := c.WriteTo(buf)
	return buf.Bytes(), e
}

// WriteTo implements [io.WriterTo]
func (c *Conf) WriteTo(w io.Writer) (int64, error) {
	var count int64
	if c.Version().IsSet() {
		vers := "#" + c.Version().String() + "\n\n"
		n, e := w.Write([]byte(vers))
		count = int64(n)
		if e != nil {
			return count, e
		}

		// TODO: add option
		ini.PrettyFormat = false   // Don't try to align equal signs.
		ini.PrettyField = true     // Separator line between fields.
		ini.PrettySectionLines = 2 // Lines before sections.
		ini.CommentPrefix = ""     // No indent in front of comments.

		defer func() {
			ini.PrettyFormat = true
			ini.PrettyField = false
			ini.PrettySectionLines = 0
			ini.CommentPrefix = " "
		}()
	} else {

		// TODO: add option
		// and MUST NOT IN VERSIONED MODE. breaks all frames structure
		c.Range(func(group string, keys []ConfKeyer) {
			for _, key := range keys {
				if key.Sprint() == "" {
					c.File.Section(group).DeleteKey(key.Name())
				}
			}
		})
	}

	n, e := c.File.WriteTo(w)

	return count + n, e
}

// SaveTo saves the data to the given dest.
// Optional fileMode defaults to [files.FileMode].
func (c *Conf) SaveTo(filePath string, fileMode ...os.FileMode) error {
	content, e := c.Bytes()
	if e != nil {
		return e
	}
	if len(fileMode) == 0 {
		return files.Save(filePath, content)
	}
	return files.Save(filePath, content, fileMode[0])
}

//
//---------------------------------------------------------------[ UNMARSHAL ]--

// SetUnmarshalFieldFunc sets a custom field parser that runs first.
// Return true when the field has been handled.
// Return false to continue with standard field parsing.
// See fieldFromConfBasic for an example.
func (c *Conf) SetUnmarshalFieldFunc(f func(elem reflect.Value, ck *ini.Key, group, key string, tag reflect.StructTag) bool) {
	c.funcUnmarshalField = f
}

// Unmarshal fills a struct of struct with data from config.
// The First level is config group, matched by the key group.
// Second level is data fields, matched by the supplied [FieldMatching] func.
func (c *Conf) Unmarshal(v any, fieldKey FieldMatching) []error {

	typ := reflect.Indirect(reflect.ValueOf(v)).Type().Elem() // Get the type of the struct behind the pointer.
	val := reflect.ValueOf(v).Elem()                          // ReflectValue of the config struct.

	// TODO: reenable for cairo-dock
	// val.Set(reflect.New(typ))                                 // Create and apply new empty struct.

	// Range over the first level of fields to find struct with tag "group".
	for i := 0; i < typ.NumField(); i++ { // Parsing all fields in group.
		group := typ.Field(i).Tag.Get("group")

		// c.log.Info("group", i, typ.Field(i).Name, typ.Field(i).Tag.Get("group"))
		// c.Log.Info("structs", group, action, typ.Field(i).Type == actType)
		if group != "" {
			// Defined group: unmarshal data.
			c.UnmarshalGroupValues(val.Elem().Field(i), group, fieldKey)
		}
	}
	return c.Errors
}

// UnmarshalGroup parse a config group to fill the ptr to struct provided.
//
// The group param must match a group in the file with the format [MYGROUP]
func (c *Conf) UnmarshalGroup(group string, v any, fieldKey FieldMatching) []error {
	conf := reflect.ValueOf(v).Elem()
	c.UnmarshalGroupValues(conf, group, fieldKey)
	return c.Errors
}

// see [UnmarshalGroup].
func (c *Conf) UnmarshalGroupValues(conf reflect.Value, group string, fieldKey FieldMatching) {
	typ := conf.Type()
	for i := 0; i < typ.NumField(); i++ { // Parsing all fields in type.
		key := fieldKey(typ.Field(i))
		c.UnmarshalField(group, key, conf.Field(i), typ.Field(i).Tag)
	}
}

// UnmarshalField.parse a single field to fill the ptr to struct provided.
func (c *Conf) UnmarshalField(group, key string, elem reflect.Value, tag reflect.StructTag) {
	ck := c.Section(group).Key(key)

	switch {
	case key == "" || key == "-" || !elem.CanInterface():
		// Dropped: invalid / blacklisted / unusable.

	case c.funcUnmarshalField != nil && c.funcUnmarshalField(elem, ck, group, key, tag):
		// Matched custom.

	case c.fieldFromConfBasic(elem, ck, group, key, tag):
		// Matched basic.

	case elem.Kind().String() == "string": // string like types often used as ref types.
		val := ck.String()
		elem.SetString(val)

	case elem.Kind().String() == "int": // Same.
		val, e := ck.Int()
		c.TestErr(e, group, key, "int like value")
		elem.SetInt(int64(val))

	case elem.Kind().String() == "uint": // Same.
		val, e := ck.Uint()
		c.TestErr(e, group, key, "uint like value")
		elem.SetUint(uint64(val))

	default:
		e := fmt.Errorf("%w: %T", ErrTypeUnknown, elem.Interface())
		c.TestErr(e, group, key, "unmarshal group")
	}
	// }
}

// Fill a single reflected field if it has the conf tag.
func (c *Conf) fieldFromConfBasic(elem reflect.Value, ck *ini.Key, group, key string, tag reflect.StructTag) bool {
	ok, e := fieldFromConfBasic(elem, ck, tag)
	c.TestErr(e, group, key, "get value: "+fmt.Sprintf("type:%T  value:%v", elem.Interface(), elem.Interface()))
	return ok
}

func fieldFromConfBasic(elem reflect.Value, ck *ini.Key, tag reflect.StructTag) (bool, error) {
	switch elem.Interface().(type) {

	case bool:
		if ck.String() != "" {
			val, e := ck.Bool()
			elem.SetBool(val)
			return true, e
		}
		return true, nil

	case int, int32, int64:
		str := ck.String()
		if str != "" {
			v, e := strconv.ParseInt(str, 0, 64)
			elem.SetInt(v)
			return true, e
		}

	case uint, uint32, uint64:
		if ck.String() != "" {
			val, e := ck.Uint()
			elem.SetUint(uint64(val))
			return true, e
		}

	case string:
		val := ck.String()
		if val == "" {
			val = tag.Get("default")
		}
		elem.SetString(val)

	case []byte:
		val := ck.String()
		if val == "" {
			val = tag.Get("default")
		}
		elem.SetBytes([]byte(val))

	case float64:
		val, e := ck.Float64()
		elem.SetFloat(val)
		return true, e

	case []bool:
		val := ck.Bools(";")
		elem.Set(reflect.ValueOf(val))

	case []int, slic.E[int]:
		val := ck.Ints(";")
		elem.Set(reflect.ValueOf(val))

	case []float64:
		val := ck.Float64s(";")
		elem.Set(reflect.ValueOf(val))

	case []string, slic.E[string]:
		val := ck.Strings(";")
		elem.Set(reflect.ValueOf(val))

	default:
		return false, nil
	}
	return true, nil
}

//
//-----------------------------------------------------------------[ MARSHAL ]--

// MarshalGroup fills the struct provided with data from the config.
//
// The group param must match a group in the file with the format [group]
func (c *Conf) MarshalGroup(group string, v any, fieldKey FieldMatching) error {
	conf := reflect.ValueOf(v).Elem()
	typ := conf.Type()

	errs := slic.Err()
	for i := 0; i < typ.NumField(); i++ { // Parsing all fields in type.
		elem := conf.Field(i)
		key := fieldKey(typ.Field(i))
		if key == "" || key == "-" || !elem.CanInterface() { // Disabled config key.
			continue
		}
		e := keyset(c.Section(group).Key(key), elem.Interface())
		errs.Append(e)
	}
	return errs.Join()
}

//
//--------------------------------------------------------------[ SET VALUES ]--

// Set assigns the value for the group/key reference.
func (c *Conf) Set(group, key string, uncast any) error {
	return keyset(c.Section(group).Key(key), uncast)
}

func keyset(todisk *ini.Key, uncast any) error {
	switch v := uncast.(type) {
	case string:
		todisk.SetValue(v)

	case []byte:
		todisk.SetValue(string(v))

	case bool,
		int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64:

		todisk.SetValue(fmt.Sprint(v))

	case []bool:
		todisk.SetValue(keyValues(v...))

	case []int:
		todisk.SetValue(keyValues(v...))

	case []float64:
		todisk.SetValue(keyValues(v...))

	case []string:
		todisk.SetValue(strings.Join(v, ";"))

	default:
		rv := reflect.ValueOf(uncast)
		switch rv.Kind() {
		case reflect.String:
			todisk.SetValue(rv.String())

		case reflect.Slice:
			if rv.Type().Elem().Kind() == reflect.String {
				strs := make([]string, rv.Len())
				for i := range rv.Len() {
					strs[i] = rv.Index(i).String()
				}
				todisk.SetValue(strings.Join(strs, ";"))
				return nil
			}
			return fmt.Errorf("config.Set unknown type: %T", uncast)

		default:
			return fmt.Errorf("config.Set unknown type: %T", uncast)
		}
	}
	return nil
}

//
//-----------------------------------------------------------------[ VERSION ]--

// ParseVersion parse semantic version from a comment string. Always returns a valid object.
// Use [Version.IsSet] to get the parsed state.
func ParseVersion(strComment string) (Version, string) {
	firstLine, comment, _ := strings.Cut(strComment, "\n")
	cut, ok := strings.CutPrefix(firstLine, "#") // Ensure and remove prefix.
	vers := NewVersion()
	if !ok {
		return vers, strComment
	}
	e := vers.Parse(cut)
	if e != nil {
		return vers, strComment
	}

	if strings.HasPrefix(comment, "#") {
		comment = "#" + strings.TrimLeft(comment, "#\n")
	}
	return vers, comment
}

// Version returns the version. Use [Version.IsSet] to get the parsed state.
func (c *Conf) Version() Version {
	return c.vers
}

func (c *Conf) VersionDetect() {
	c.File.DeleteSection(ini.DefaultSection)

	sect := slic.Get(c.File.Sections(), 0)
	if sect == nil {
		fmt.Println("empty config")

		// TODO: NEED ERROR
		// c.Log.NewWarn("conf detect version", "no sections")
		return
	}
	c.vers, sect.Comment = ParseVersion(sect.Comment)
	// c.Log.NewWarn("version "+c.Version.String(), c.filePath)
}

type Version interface {
	Ints() (major, minor, micro int)              // Version real value.
	IsEqualOrHigher(Version) (equal, higher bool) // Higher is true if giver version if superior.
	IsSet() bool                                  // True when set from int, or from string without error.
	Parse(str string) error                       // Detect source version from comment string.
	Set(major, minor, micro int) Version          // Force new version value.
	String() string                               // Format: "%d.%d.%d", major, minor, micro

	// Upgrade sets the upgraded version
	//
	//  - [UpgradeMicro]  x   . y   . z+1
	//  - [UpgradeMinor]  x   . y+1 . 0
	//  - [UpgradeMajor]  x+1 . 0   . 0
	Upgrade(UpgradeType)
}

type UpgradeType uint8

const (
	UpgradeNone UpgradeType = iota
	UpgradeMicro
	UpgradeMinor
	UpgradeMajor
)

func (u UpgradeType) String() string {
	return []string{"None", "Micro", "Minor", "Major"}[u]
}

func NewVersion() Version { return &version{} }

type version struct {
	major, minor, micro int
	set                 bool
}

func (v *version) Parse(str string) error {
	split := strings.Split(str, ".")
	if len(split) < 3 { // Ensure 3 values.
		return fmt.Errorf("version %w: expected: int.int.int have: %s", ErrBadFormat, str)
	}
	var e error
	for i, ptr := range []*int{&v.major, &v.minor, &v.micro} {
		*ptr, e = strconv.Atoi(split[i]) // Ensure they're int.
		if e != nil {
			return fmt.Errorf("version %w: expected: int.int.int have: %s", e, str)
		}
	}
	v.set = true
	return nil
}

func (v *version) Set(major, minor, micro int) Version {
	v.major, v.minor, v.micro = major, minor, micro
	v.set = true
	return v
}

func (v version) Ints() (major, minor, micro int) {
	return v.major, v.minor, v.micro
}

func (v version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.major, v.minor, v.micro)
}

func (v version) IsSet() bool {
	return v.set
}

func (v version) IsEqualOrHigher(test Version) (equal, higher bool) {
	v1, v2, v3 := v.Ints()
	t1, t2, t3 := test.Ints()

	equal = v1 == t1 && v2 == t2 && v3 == t3

	higher = t1 > v1 ||
		t1 == v1 && t2 > v2 ||
		t1 == v1 && t2 == v2 && t3 > v3

	return equal, higher
}

func (v *version) Upgrade(delta UpgradeType) {
	switch delta {
	case UpgradeMicro:
		v.micro++

	case UpgradeMinor:
		v.minor++
		v.micro = 0

	case UpgradeMajor:
		v.major++
		v.minor = 0
		v.micro = 0
	}
}

//
//---------------------------------------------------------------[ CONFKEYER ]--

// confKey implements ConfKeyer
type confKey struct {
	key *ini.Key
	extValuer
}

type extValuer interface {
	valuer.Valuer
	Get(any) error
	Set(any) error
}

func NewConfKeyer(key *ini.Key, val valuer.Valuer) ConfKeyer {
	return &confKey{key: key, extValuer: val.(extValuer)}
}

func (ck *confKey) Name() string          { return ck.key.Name() }
func (ck *confKey) Get(v any) error       { return ck.extValuer.Get(v) }
func (ck *confKey) Set(v any) error       { return ck.extValuer.Set(v) }
func (ck *confKey) Comment() string       { return ck.key.Comment }
func (ck *confKey) SetComment(str string) { ck.key.Comment = str }

//
//---------------------------------------------------------------[ GET VALUE ]--

// Valuer returns the valuer for the given group/key combo.
func (c *Conf) Valuer(group, key string) valuer.Valuer {
	v, e := c.newValue(group, key)
	if c.TestErr(e, group, key, "get valuer") {
		return &value{Err: e}
	}
	return v
}

// Get returns the value for the given group/key combo.
func (c *Conf) Get(group, key string, v any) error {
	valuer, e := c.newValue(group, key)
	if e != nil {
		return e
	}
	return valuer.Get(v)
}

func (c *Conf) keyer(group, key string) (*ini.Key, error) {
	sect, e := c.GetSection(group)
	if e != nil {
		return nil, e
	}
	k, e := sect.GetKey(key)
	if e != nil {
		return nil, e
	}
	return k, nil
}

type Keyer interface {
	keyer(group, key string) (*ini.Key, error)
}

func Value[T Allowed](c Keyer, group, key string) (T, error) {
	var zero T
	k, e := c.keyer(group, key)
	if e != nil {
		return zero, e
	}
	return Cast[T](k)
}

func Cast[T Allowed](k *ini.Key) (T, error) {
	var zero T
	switch any(zero).(type) {
	case bool:
		z, e := k.Bool()
		return any(z).(T), e

	case int:
		cast, e := k.Int()
		return any(cast).(T), e

	case uint:
		cast, e := k.Uint()
		return any(cast).(T), e

	case float64:
		cast, e := k.Float64()
		return any(cast).(T), e

	case string:
		cast, ok := any(k.String()).(T)
		if !ok {
			return zero, fmt.Errorf(FmtBadType, ErrBadType, cast, zero)
		}
		return any(cast).(T), nil

	case []bool:
		cast, ok := any(k.Bools(";")).(T)
		if !ok {
			return zero, fmt.Errorf(FmtBadType, ErrBadType, cast, zero)
		}
		return any(cast).(T), nil

	case []int:
		cast, ok := any(k.Ints(";")).(T)
		if !ok {
			return zero, fmt.Errorf(FmtBadType, ErrBadType, cast, zero)
		}
		return any(cast).(T), nil

	case []float64:
		cast, ok := any(k.Float64s(";")).(T)
		if !ok {
			return zero, fmt.Errorf(FmtBadType, ErrBadType, cast, zero)
		}
		return any(cast).(T), nil

	case []string:
		cast, ok := any(k.Strings(";")).(T)
		if !ok {
			return zero, fmt.Errorf(FmtBadType, ErrBadType, cast, zero)
		}
		return any(cast).(T), nil
	}
	return zero, ErrTypeUnknown
}

func (c *Conf) newValue(group, key string) (*value, error) {
	sect, e := c.GetSection(group)
	if e != nil {
		return nil, e
	}
	k, e := sect.GetKey(key)
	if e != nil {
		return nil, e
	}
	return &value{k: k}, nil
}

// value gives access to a storage group/key value. Implements cftype.Valuer
type value struct {
	k   *ini.Key
	Err error
}

func (o *value) Error() error {
	return o.Err
}

// Get assigns the value to the given pointer to value (of the matching type).
func (o *value) Get(ptr any) error {
	if o.Err != nil {
		return o.Err
	}
	switch v := ptr.(type) {
	case *bool:
		*v, o.Err = o.k.Bool()

	case *int:
		*v, o.Err = o.k.Int()

	case *uint:
		*v, o.Err = o.k.Uint()

	case *float64:
		*v, o.Err = o.k.Float64()

	case *[]byte:
		*v = []byte(o.k.String())

	case *string:
		*v = o.k.String()

	case *[]bool:
		*v = o.k.Bools(";")

	case *[]int:
		*v = o.k.Ints(";")

	case *[]float64:
		*v = o.k.Float64s(";")

	case *[]string:
		*v = o.k.Strings(";")

	default:
		// fmt.Printf("confini key %s %s: %s: %T\n", o.group, o.name, ErrTypeUnknown, ptr)
		_, file, line, _ := runtime.Caller(1)
		fmt.Println(file, line)
		_, file, line, _ = runtime.Caller(2)
		fmt.Println(file, line)
		_, file, line, _ = runtime.Caller(3)
		fmt.Println(file, line)
		_, file, line, _ = runtime.Caller(4)
		fmt.Println(file, line)
		return fmt.Errorf("%w: %T %#v", ErrTypeUnknown, ptr, ptr)
	}
	return o.Err
}

// Bool returns the value as bool.
func (o *value) Bool() (v bool) {
	v, o.Err = o.k.Bool()
	return v
}

// Int returns the value as int.
func (o *value) Int() (v int) {
	v, o.Err = o.k.Int()
	return v
}

// Float returns the value as float64.
func (o *value) Float() (v float64) {
	v, o.Err = o.k.Float64()
	return v
}

// String returns the value as string.
func (o *value) String() (v string) {
	return o.k.String()
}

// ListBool returns the value as list of bool.
func (o *value) ListBool() (v []bool) {
	return o.k.Bools(";")
}

// ListInt returns the value as list of int.
func (o *value) ListInt() (v []int) {
	return o.k.Ints(";")
}

// ListFloat returns the value as list of float64.
func (o *value) ListFloat() (v []float64) {
	return o.k.Float64s(";")
}

// ListString returns the value as list of string.
func (o *value) ListString() (v []string) {
	return o.k.Strings(";")
}

// Set sets the pointed keyfile key value.
func (o *value) Set(v any) error { return keyset(o.k, v) }

// Sprint returns the value as printable text.
func (o *value) Sprint() string {
	str, _ := strings.CutSuffix(o.String(), ";")
	return str
}

// SprintI returns the value as printable text of the element at position I in
// the list if possible.
func (o *value) SprintI(id int) string {
	list := o.ListString()
	if id >= len(list) {
		println("valuer SprintI. out of range:", id, list)
		return ""
	}
	return list[id]
}

// Count returns the number of elements in the list.
func (o *value) Count() int { return len(o.ListString()) } // unsure.
