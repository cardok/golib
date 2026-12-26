package confini_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/cardok/golib/confini" // Config parser.
	"github.com/cardok/golib/logr"

	"go-simpler.org/assert"
	. "go-simpler.org/assert/EF"
)

func ExampleConf_UnmarshalGroup() {
	log := logr.NewRaw("confini")
	cfg, e := confini.Load(iniTypes) // Load config data.
	if log.Err(e, "example load config") {
		return
	}

	data := &Basic{}
	errs := cfg.UnmarshalGroup("Basic", data, confini.MatchField) // Unmarshal the Basic group.

	printError(errs...)
	fmt.Println(toTemplate(tmplBasic, data))
	// Output:
	// Bool      true
	// Int       1
	// Uint      2
	// Float64   3.4
	// String    str
	// Byte      byt
}

func ExampleConf_MarshalGroup() {
	data := &Basic{
		Bool:    true,
		Int:     1,
		Uint:    2,
		Float64: 3.4,
		String:  "str",
		Byte:    []byte("byt"),
	}

	cfg := confini.New()
	e := cfg.MarshalGroup("Basic", data, confini.MatchField) // Marshal the Basic group.
	printError(e)

	cfg.Version().Set(1, 2, 3) // Optional, but nice to test.

	b, e := cfg.Bytes()
	printError(e)

	fmt.Println(string(b))
	// Output:
	// #1.2.3
	//
	// [Basic]
	//
	// Bool=true
	//
	// Int=1
	//
	// Uint=2
	//
	// Float64=3.4
	//
	// String=str
	//
	// Byte=byt
}

func ExampleConf_Range() {
	cfg, _ := LoadConfig()

	cfg.Range(func(group string, keys []confini.ConfKeyer) {
		fmt.Printf("%-10s%-10s%-s\n", group, keys[0].Name(), keys[0].Sprint())
	})
	// Output:
	// Basic     Bool      true
	// List      Bools     true;false;true
	// Options   IntLike   7
}

//
//-------------------------------------------------------------------[ TESTS ]--

func printError(errs ...error) {
	for _, e := range errs {
		if e != nil {
			fmt.Println(e)
		}
	}
}

func GetLoaded() *confini.Conf {
	cfg, e := confini.Load(iniTypes)
	if e != nil {
		panic("can't load config string")
	}
	cfg.SetUnmarshalFieldFunc(unmarshalCustomT)
	data := &BaseStruct{}
	cfg.Unmarshal(&data, confini.MatchTagOrField)
	return cfg
}

// var log = logr.NewRaw("confini")

func TestLoad_empty(t *testing.T) {
	cfg, e := confini.Load()
	assert.NoErr[E](t, e)
	b, e := cfg.Bytes()
	assert.NoErr[E](t, e)
	assert.Equal[E](t, b, nil)
}

const iniComments = `#Section 1
[sect1]

#A 1
aone=vone

#A 2
atwo=vtwo


#Section 2
[sect2]

#B 1
bone=wone

#B 2
btwo=wtwo
`

func TestConf_Load_Reader(t *testing.T) {
	kprefix := []string{"a", "b"}
	ktext := []string{"one", "two"}
	vprefix := []string{"v", "w"}
	ctext := []string{"1", "2"}

	cfg, e := confini.Load(strings.NewReader(iniComments))
	assert.NoErr[E](t, e, "Load iniComments")
	assert.Equal[E](t, len(cfg.SectionStrings()), 2, "section count")
	for snum, sname := range []string{"sect1", "sect2"} {
		sect := cfg.Section(sname)
		assert.Equal[E](t, sect.Name(), sname, "section Name")
		assert.Equal[E](t, sect.Comment, strings.Replace(sname, "sect", "#Section ", 1), "section Comment")

		assert.Equal[E](t, len(sect.Keys()), 2, "section count")
		for knum, key := range sect.Keys() {
			assert.Equal[E](t, key.Name(), kprefix[snum]+ktext[knum], "key Name")
			assert.Equal[E](t, key.Value(), vprefix[snum]+ktext[knum], "key Value")
			assert.Equal[E](t, key.Comment, "#"+string(byte(kprefix[snum][0])-32)+" "+ctext[knum], "key Comment")
		}
	}

}

const iniValues = `[values]
bool=true
int=1
uint=2
float=1.1
string=any
bools=true;0;1
ints=1;2
floats=1.2;3.4
strings=any;more
`

func TestConf_Get(t *testing.T) {
	cfg, e := confini.Load(iniValues)
	assert.NoErr[E](t, e, "Load iniValues")

	for key, ptr := range map[string]any{
		"bool":    true,
		"int":     1,
		"uint":    2,
		"float":   1.1,
		"string":  "any",
		"bools":   []bool{true, false, true},
		"ints":    []int{1, 2},
		"floats":  []float64{1.2, 3.4},
		"strings": []string{"any", "more"},
	} {
		switch v := (ptr).(type) {
		case bool:
			zero := false
			cfg.Get("values", key, &zero)
			assert.Equal[E](t, v, zero, "value")

		case int:
			zero := 0
			cfg.Get("values", key, &zero)
			assert.Equal[E](t, v, zero, "value")

		case uint:
			zero := uint(0)
			cfg.Get("values", key, &zero)
			assert.Equal[E](t, v, zero, "value")

		case float64:
			zero := 0.
			cfg.Get("values", key, &zero)
			assert.Equal[E](t, v, zero, "value")

		case string:
			zero := ""
			cfg.Get("values", key, &zero)
			assert.Equal[E](t, v, zero, "value")

		case []bool:
			zero := []bool{}
			cfg.Get("values", key, &zero)
			assert.Equal[E](t, v, zero, "value")

		case []int:
			zero := []int{}
			cfg.Get("values", key, &zero)
			assert.Equal[E](t, v, zero, "value")

		case []float64:
			zero := []float64{}
			cfg.Get("values", key, &zero)
			assert.Equal[E](t, v, zero, "value")

		case []string:
			zero := []string{}
			cfg.Get("values", key, &zero)
			assert.Equal[E](t, v, zero, "value")
		}
	}

	// str, e = confini.Get[string](cfg, "sect1", "aone")
	// assert.NoError(t, e, "NewFromReader")

}

//---------------------------------------------------------[ UNMARSHAL TYPES ]--

var iniAllTypes = `[Test]
B=true
I=1
U=2
F=1.1
S=a
By=b
Lb=true;true
Li=1;2
Lf=1.2;3.4
Ls=a;b
`

type groupTypes struct {
	B  bool
	I  int
	U  uint
	F  float64
	S  string
	By []byte
	Lb []bool
	Li []int
	Lf []float64
	Ls []string
}

func TestConf_UnmarshalGroup_Types(t *testing.T) {
	cfg, e := confini.Load(iniAllTypes)
	assert.NoErr[E](t, e, "Load iniAllTypes")

	data := &groupTypes{}
	errs := cfg.UnmarshalGroup("Test", data, confini.MatchTagOrField)
	assert.NoErr[E](t, errors.Join(errs...), "Unmarshal")

	fmt.Printf("%##v\n", data)
	assert.Equal[E](t, data.B, true, "bool")
	assert.Equal[E](t, data.I, 1, "int")
	assert.Equal[E](t, data.U, uint(2), "uint")
	assert.Equal[E](t, data.F, 1.1, "float")
	assert.Equal[E](t, data.S, "a", "string")
	assert.Equal[E](t, data.By, []byte("b"), "bytes")
	assert.Equal[E](t, data.Lb, []bool{true, true}, "bools")
	assert.Equal[E](t, data.Li, []int{1, 2}, "ints")
	assert.Equal[E](t, data.Lf, []float64{1.2, 3.4}, "floats")
	assert.Equal[E](t, data.Ls, []string{"a", "b"}, "strings")
}

func TestFileVersion(t *testing.T) {
	for _, v := range []struct {
		major, minor, micro    int
		input, version, remain string
	}{
		{0, 0, 0, "fail", "", "fail"},
		{0, 0, 0, "#1\n#\n", "", "#1\n#\n"},
		{0, 0, 0, "#a.a.a\n#\n", "", "#a.a.a\n#\n"},
		{0, 1, 2, "#0.1.2", "0.1.2", ""},                   // Minimal
		{2, 3, 4, "#2.3.4\n#56", "2.3.4", "#56"},           // With more
		{3, 4, 5, "#3.4.5\n#\n#\n#more", "3.4.5", "#more"}, // Extra spacers removed
		{4, 5, 6, "#4.5.6\n#\n#\n#\n# extra space", "4.5.6", "# extra space"},
	} {
		vers, remain := confini.ParseVersion(v.input)
		assert.Equal[E](t, remain, v.remain, "remain")
		if v.version == "" {
			assert.Equal[E](t, vers.IsSet(), false, "no version")
		} else {
			assert.Equal[E](t, vers.String(), v.version, "version")
			major, minor, micro := vers.Ints()
			assert.Equal[E](t, major, v.major, "major")
			assert.Equal[E](t, minor, v.minor, "minor")
			assert.Equal[E](t, micro, v.micro, "micro")
		}
	}
}

var versionUpgrade = []struct {
	c1, c2, c3    int // current
	up            confini.UpgradeType
	t1, t2, t3    int // test
	equal, higher bool
}{
	{1, 0, 0, confini.UpgradeNone, 0, 2, 2, false, false},
	{1, 1, 0, confini.UpgradeNone, 1, 0, 2, false, false},
	{1, 1, 1, confini.UpgradeNone, 1, 1, 1, true, false}, // Upgrade test starts here.
	{1, 1, 1, confini.UpgradeMicro, 1, 1, 2, false, true},
	{1, 1, 1, confini.UpgradeMinor, 1, 2, 0, false, true},
	{1, 1, 1, confini.UpgradeMajor, 2, 0, 0, false, true},
}

func TestVersion_IsEqualOrHigher(t *testing.T) {
	for _, v := range versionUpgrade {
		current := confini.NewVersion().Set(v.c1, v.c2, v.c3)
		test := confini.NewVersion().Set(v.t1, v.t2, v.t3)
		equal, higher := current.IsEqualOrHigher(test)
		assert.Equal[E](t, equal, v.equal, "equal")
		assert.Equal[E](t, higher, v.higher, "higher")
	}
}

func TestVersion_Upgrade(t *testing.T) {
	for i, v := range versionUpgrade[2:] {
		vers := confini.NewVersion().Set(v.c1, v.c2, v.c3)
		vers.Upgrade(v.up)
		major, minor, micro := vers.Ints()
		assert.Equal[E](t, major, v.t1, "major i=%d", i)
		assert.Equal[E](t, minor, v.t2, "minor i=%d", i)
		assert.Equal[E](t, micro, v.t3, "micro i=%d", i)
	}
}

func TestFileUpgrader(t *testing.T) {
	oldConf := strings.NewReader("#0.1.0\n\n" + iniComments)
	newConf := strings.NewReader("#0.1.2\n\n" + iniComments)
	c, e := confini.FileUpgrader(oldConf, newConf)
	assert.NoErr[E](t, e, "FileUpgrader")
	// assert.Equal(t, "0.1.2", c.Version.String(), "Version")
	equal, _ := c.Version().IsEqualOrHigher(confini.NewVersion().Set(0, 1, 2))
	assert.Equal[E](t, equal, true, "version")

	data, e := c.Bytes()
	assert.NoErr[E](t, e, "Bytes")
	exp := "#0.1.2\n\n" + iniComments

	assert.Equal[E](t, string(data), exp, "upgrade content")
}

// func newFromSource(t *testing.T, str string) *confini.Conf {
// 	cfg, e := confini.Load(str) // Load config data.
// 	assert.NoError(t, e, "Load")
// 	return cfg
// }

// fmt.Printf("%##v\n", ini.LoadOptions())

// cfg.Set(pack.Source.Group(), "category", 1)
// cfg.Set(pack.Source.Group(), "version", pack.Version)
// cfg.Set(pack.Source.Group(), "act as launcher", false)

// e = cfg.MarshalGroup(pack.Source.Group(), &struct {
// 	Category        int    `ini:"category"`
// 	Version         string `ini:"version"`
// 	ActAsLauncher   bool   `ini:"act as launcher"`
// 	IsMultiInstance bool   `ini:"multi-instance"`
// }{
// 	Category:        pack.Category,
// 	Version:         pack.Version,
// 	ActAsLauncher:   pack.ActAsLauncher,
// 	IsMultiInstance: pack.IsMultiInstance,
// })
// assert.NoError(t, e, "MarshalGroup")

// const confFile = "cmd/cdc/data/rework.conf"
// file := filepath.Join("..", "..", confFile)
// conf, e := config.NewFromFile(filepath.Abs(file))

// const appDir = "../../applets"

// const appDir = "/home/sqp/go/src/github.com/sqp/godock/applets"

// appname := "DiskActivity"

// filename, e := filepath.Abs(filepath.Join(appDir, appname, appname+".conf"))
// assert.NoError(t, e, "filepath.Abs")

// filename := "../../cmd/dlog/test/current_theme/cairo-dock.conf"
// cfg, e := confini.NewFromFile(logr.NewLog(logr.Logs), filename)

// func toZero(v any) any {
// 	switch (v).(type) {
// 	case bool:
// 		return false

// 	case int:
// 		return 0

// 	case float64:
// 		return 0.

// 	case string:
// 		return ""

// 	case []bool:
// 		return []bool{}

// 	case []int:
// 		return []int{}

// 	case []float64:
// 		return []float64{}

// 	case []string:
// 		return []string{}
// 	}
// 	return nil
// }
