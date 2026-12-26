// Package reveal provides struct reflection utilities.
package reveal

import (
	"errors"
	"fmt"
	"os"
	"reflect"
)

var (
	ErrBadType = errors.New("bad type")
)

const (
	FmtNotFound = "%w: no method named '%T.%s' with signature %T" // error, object, methodName, expected signature.
	FmtBadType  = "%w: %T.%s has signature %T instead of %T"      // error, object, methodName, signature found, expected signature.
)

// MethodByName finds an object method and try to assert it to the correct type.
// Does nothing if methName is empty.
func MethodByName[Fn any](rv reflect.Value, methName string) (Fn, error) {
	var zero Fn
	if methName == "" {
		return zero, nil
	}

	// rval := reflect.ValueOf(o)
	_, ok := rv.Type().MethodByName(methName)
	if !ok {
		return zero, fmt.Errorf(FmtNotFound, os.ErrInvalid, rv.Interface(), methName, zero)
	}
	uncast := rv.MethodByName(methName).Interface()
	call, ok := uncast.(Fn)
	if !ok {
		return zero, fmt.Errorf(FmtBadType, ErrBadType, rv.Interface(), methName, uncast, zero)
	}
	return call, nil
}

//
//------------------------------------------------------------[ WALK ]-- // github.com/Tom5521/gtk4tools/

type Iter func(reflect.Value, reflect.StructField)

func WalkInto(rvalue reflect.Value, tag string, action Iter) {
	// rvalue := reflect.ValueOf(t)
	if v := rvalue.Kind(); v == reflect.Pointer || v == reflect.Interface {
		rvalue = rvalue.Elem()
	}

	rtype := rvalue.Type()
	// rtype := reflect.TypeOf(t)
	if rtype.Kind() == reflect.Pointer {
		rtype = rtype.Elem()
	}
	Struct(rvalue, rtype, tag, action)
}

func Struct(value reflect.Value, str reflect.Type, tag string, action Iter) {
	for i := range str.NumField() {
		t := str.Field(i)
		if !t.IsExported() {
			continue
		}

		v := value.Field(i)

		_, hasTag := t.Tag.Lookup(tag)

		if t.Type.Kind() == reflect.Struct { // Recursive.
			if tag != "" && hasTag {
				action(v, t) // Except if tag has matched.
			} else {
				Struct(v, t.Type, tag, action)
			}

			continue
		}
		action(v, t)
	}
}

func FetchPrint(in reflect.Value, tag string) {
	WalkInto(in, tag, func(v reflect.Value, sf reflect.StructField) { //} func(v reflect.Value, sf reflect.StructField) string {
		fmt.Println(sf.Name, "\t", v.Type().String())
		// return tag
	})
}
