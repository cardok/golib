package confini_test

import (
	"bytes"
	"fmt"
	"reflect"
	"text/template"

	"github.com/cardok/go-ini"
	"github.com/cardok/golib/confini"
)

func LoadConfig() (*confini.Conf, *BaseStruct) {
	cfg, e := confini.Load(iniTypes) // Load config data.
	if e != nil {
		panic("can't load config string: " + e.Error())
	}

	cfg.SetUnmarshalFieldFunc(unmarshalCustomT) // Optional parse custom types or override standard.

	data := &BaseStruct{}                         // Create pointer.
	cfg.Unmarshal(&data, confini.MatchTagOrField) // Unmarshal with pointer to pointer.
	return cfg, data
}

func unmarshalCustomT(elem reflect.Value, ck *ini.Key, group, key string, tag reflect.StructTag) bool {
	switch elem.Interface().(type) {
	case CustomT: // Match our type.
		val, err := ck.Int()
		if err != nil {
			return false
		}
		elem.SetInt(int64(val)) // Apply reflect value .
		return true             // True when the field has been matched.
	}
	return false
}

func Example() {
	_, data := LoadConfig()
	fmt.Println(toTemplate(tmplFull, data))

	// Output:
	// Bool      true
	// Int       1
	// Uint      2
	// Float64   3.4
	// String    str
	// Byte      byt
	// Bools     [true false true]
	// Ints      [1 2]
	// Float64s  [3.4 5.6]
	// Strings   [a b c]
	// DefStr    go
	// DefByte   pher
	// WithTag   used tag
	// Ignored   false
	// IntLike   7
	// UintLike  8
	// Custom    42
}

//--------------------------------------------------------[ STRUCTS AND DATA ]--

// First level struct.
//
//	-Match structs without pointer with the 'group' tag.
//	-Unlimited structs number.
//	-Multiple structs can have the same 'group'.
type BaseStruct struct {
	Basic `group:"Basic"`
	List  `group:"List"`

	Renamed Options     `group:"Options"`
	Another CustomTypes `group:"Options"`
}

type Basic struct { // Second level, a basic data struct.
	Bool    bool
	Int     int
	Uint    uint
	Float64 float64
	String  string
	Byte    []byte
}

type List struct {
	Bools    []bool
	Ints     []int
	Float64s []float64
	Strings  []string
}

// Parsing options.
type Options struct {
	DefStr  string `default:"go"`   // Set default value (string, []byte).
	DefByte []byte `default:"pher"` //
	WithTag string `conf:"keyName"` // Match field by tag. Useful for lowercase keys.
	Ignored bool   `conf:"-"`       // Not matched on any FieldMatching.
}

type CustomTypes struct {
	IntLike  IntLike // Automatic int or uint like, for enums.
	UintLike UintLike
	Custom   CustomT // Match special types with SetUnmarshalFieldFunc.
}

type IntLike int
type UintLike uint

type CustomT int

var iniTypes = []byte(`
#0.0.1

[Basic]
Bool=true
Int=1
Uint=2
Float64=3.4
String=str
Byte=byt

[List]
Bools=true;false;true
Ints=1;2
Float64s=3.4;5.6
Strings=a;b;c

[Options]
IntLike=7
UintLike=8
DefStr=
DefByte=
keyName=used tag
Ignored=true
Custom=42
`)

const tmplBasic = `
Bool      {{.Bool}}
Int       {{.Int}}
Uint      {{.Uint}}
Float64   {{.Float64}}
String    {{.String}}
Byte      {{printf "%s" .Byte}}
`

const tmplFull = tmplBasic + `Bools     {{printf "%v" .Bools}}
Ints      {{printf "%v" .Ints}}
Float64s  {{printf "%v" .Float64s}}
Strings   {{printf "%v" .Strings}}
DefStr    {{.Renamed.DefStr}}
DefByte   {{printf "%s" .Renamed.DefByte}}
WithTag   {{.Renamed.WithTag}}
Ignored   {{.Renamed.Ignored}}
IntLike   {{.Another.IntLike}}
UintLike  {{.Another.UintLike}}
Custom    {{.Another.Custom}}
`

func toTemplate(cfgTmpl string, data any) string {
	t, err := template.New("confini").Parse(cfgTmpl)
	if err != nil {
		panic(err)
	}

	buf := bytes.NewBufferString("")
	if err := t.Execute(buf, data); err != nil {
		panic(err)
	}
	return buf.String()
}

// cfg.Log.Info(group, keys)

// cfg.WalkGroups(func(group string, keys []confini.ConfKeyer) {
// 	fmt.Println("-- " + group + " --")
// 	for _, key := range keys {
// 		fmt.Printf("%-10s%v\n", key.Name(), key.Sprint())
// 	}
// })
