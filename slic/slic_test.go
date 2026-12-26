package slic_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/cardok/golib/slic"

	"go-simpler.org/assert"
	. "go-simpler.org/assert/EF"
)

func ExampleErr() {
	errs := slic.Err()
	for i := 0; i < 5; i++ { // Loop with action that can fail multiple times.
		errs.Append(nil)
	}
	fmt.Println(errs.Join()) // <nil>

	errs.Append(errors.New("e"))
	fmt.Println(errs.Join()) // e

	fmt.Println(slic.Err(errors.New("f")).Append(errors.New("g")).Join())

	// Output:
	// <nil>
	// e
	// f
	// g
}

func ExampleAppendIf() {
	var s []string
	for i, str := range []string{"zero", "one", "two", "three", "four"} {
		s = slic.AppendIf(s, i%2 == 0, str)
	}
	fmt.Println(s)

	// Output:
	// [zero two four]
}

func ExampleContains() {
	fmt.Println(slic.Contains(1, 1, 2, 3, 4))
	fmt.Println(slic.Contains(0, 1, 2, 3, 4))
	// Output:
	// true
	// false
}

func ExampleFilter() {
	list := []int{0, 1, 2, 3, 4, 5}
	isEven := func(i int) bool { return i%2 == 0 }
	isNotZero := func(i int) bool { return i != 0 }
	fmt.Println(slic.Filter(list, isEven))
	fmt.Println(slic.Filter(list, isNotZero))
	fmt.Println(slic.Filter(list, isNotZero, isEven))
	// Output:
	// [0 2 4]
	// [1 2 3 4 5]
	// [2 4]
}

func ExampleFilterEmpty() {
	list := slic.FilterEmpty("", "returns", "", "curated", "list", "")
	fmt.Println(len(list), list)
	fmt.Println(slic.FilterEmpty(0, 1, 0, 0, 2, 0, 0))
	// Output:
	// 3 [returns curated list]
	// [1 2]
}

func ExampleFirstNonZero() {
	fmt.Println(slic.FirstNonZero("", "ok", "bad"))
	fmt.Println(slic.FirstNonZero(0, 1, 2))
	fmt.Println(slic.FirstNonZero(nil, &[]int{1}, &[]int{2}))
	// Output:
	// ok
	// 1
	// &[1]
}

func ExampleGroup() {
	toGroup := func(str string) string { return str[:1] }
	byGroup := slic.Group(toGroup, "aaa", "aab", "aac", "baa", "bab", "bac")

	isRounded := func(v float64) bool { return v == float64(int64(v)) }
	byRounded := slic.Group(isRounded, 1., 1.1, 1.2, 2., 2.1, 2.2)

	fmt.Printf("A: %v\nB: %v\nfalse: %v\ntrue: %v",
		byGroup["a"], byGroup["b"], byRounded[false], byRounded[true])

	// Output:
	// A: [aaa aab aac]
	// B: [baa bab bac]
	// false: [1.1 1.2 2.1 2.2]
	// true: [1 2]
}

func ExampleCast() {
	type Object struct{ Name string }
	cast := func(str string) Object { return Object{Name: str} }
	byGroup := slic.Cast(cast, "one", "two")
	fmt.Printf("%+v\n", byGroup)

	// Output:
	// [{Name:one} {Name:two}]
}

func ExampleToMap() {
	type Object struct{ Name string }
	cast := func(str string) Object { return Object{Name: str} }
	byGroup := slic.ToMap(cast, "one", "two")
	fmt.Printf("%+v\n", byGroup)

	// Output:
	// map[{Name:one}:one {Name:two}:two]
}

func ExampleNew() {
	s := slic.New(1, 2, 3)
	s.Remove(2)
	s.Clear()
	s.Append(1, 2)
	s.Prepend(5)

	total := 0
	s.Range(func(i int) { total += i })
	fmt.Println(total)

	// Output:
	// 8
}

func ExampleE_AppendIf() {
	s := slic.New[string]()
	for i, str := range []string{"one", "two", "three", "four"} {
		s.AppendIf(i%2 == 0, str)
	}
	fmt.Println(s.Slice())

	// Output:
	// [one three]
}

func ExampleE_Get() {
	s := slic.New(1, 2, 3, 4)

	// Get normal slice index, or negative to reference from end of list.
	// Out of range returns the zero value for the type.
	c := len(s) // 4
	fmt.Println(
		s.Get(0), s.Get(c-1), // First and last item.
		s.Get(-1), s.Get(-c), // Last and first, relative from end of list.
		s.Get(c), s.Get(-c-1), // Out of range: zero value.
	)

	// Output:
	// 1 4 4 1 0 0
}

func ExampleE_Contains() {
	fmt.Println(slic.New(1, 2, 3, 4).Contains(1))
	fmt.Println(slic.New(1, 2, 3, 4).Contains(0))
	// Output:
	// true
	// false
}

func ExampleE_FirstNonEmpty() {
	fmt.Println(slic.New("", "ok", "bad").FirstNonEmpty())
	fmt.Println(slic.New(nil, &[]int{1}, &[]int{2}).FirstNonEmpty())
	// Output:
	// ok
	// &[1]
}

func ExampleE_Filter() {
	isEven := func(i int) bool { return i%2 == 0 }
	fmt.Println(slic.New(1, 2, 3, 4, 5).Filter(isEven))
	// Output:
	// [2 4]
}

func TestAddRemove(t *testing.T) {
	l := slic.New(1, 2, 3)
	assert.Equal[E](t, l.Slice(), []int{1, 2, 3}, "new")
	assert.Equal[E](t, l.Len(), 3, "len")
	l.Remove(2)
	assert.Equal[E](t, l.Slice(), []int{1, 3}, "remove")
	l.Clear()
	assert.Equal[E](t, l.Len(), 0, "clear")
	l.Append(4, 5)
	assert.Equal[E](t, l.Slice(), []int{4, 5}, "append")
	l.Insert(6, 0)
	assert.Equal[E](t, l.Slice(), []int{6, 4, 5}, "insert")
	l.Insert(7, 2)
	assert.Equal[E](t, l.Slice(), []int{6, 4, 7, 5}, "insert")
	assert.Equal[E](t, l.Index(7), 2, "index")

	total := 0
	l.Range(func(i int) { total += i })
	assert.Equal[E](t, total, 22, "range")

	assert.Equal[E](t, l.Index(42), -1, "index not found")
	assert.IsErr[E](t, l.Insert(42, -1), slic.ErrOutOfRange, "ErrOutOfRange")
	assert.IsErr[E](t, l.Remove(-1), slic.ErrNotFound, "ErrNotFound")
}

func TestMoveDeltaFunc(t *testing.T) {
	data := []string{"zero", "one", "two", "three", "four"}
	isEqual := func(s string) func(string) bool { return func(test string) bool { return s == test } }
	for _, test := range []struct {
		str   string
		delta int
		out   []string
		msg   string
	}{
		{"zero", 1, []string{"one", "zero", "two", "three", "four"}, "move pos 0 by 1"},
		{"zero", 10, []string{"one", "two", "three", "four", "zero"}, "move pos 0 by 10 (past last)"},
		{"zero", -1, data, "move pos 0 by -1 (no change)"},
		{"four", 1, data, "move pos 4 by 1 (no change)"},
		{"zero", -1, []string{"zero", "one", "two", "three", "four"}, "move pos 0 by -1"},
		{"four", -1, []string{"zero", "one", "two", "four", "three"}, "move pos 4 by -1"},
		{"four", -10, []string{"four", "zero", "one", "two", "three"}, "move pos 4 by -10 (past first)"},
	} {
		cp := make([]string, len(data))
		copy(cp, data)
		assert.Equal[E](t, slic.MoveDeltaFunc(isEqual(test.str), test.delta, cp...), test.out, test.msg)
	}

	l := slic.E[int]{1, 2, 3, 4, 5}
	assert.Equal[E](t, l.String(), "[]int=5")
}

func TestString(t *testing.T) {
	l := slic.E[int]{1, 2, 3, 4, 5}
	assert.Equal[E](t, l.String(), "[]int=5")
}

func TestE_FilterEmpty(t *testing.T) {
	l := slic.E[int]{0, 1, 0, 3, 0, 5, 0}.FilterEmpty()
	assert.Equal[E](t, l.Slice(), []int{1, 3, 5})
}

func TestErrorPaths(t *testing.T) {
	v := slic.New[int]().FirstNonEmpty()
	assert.Equal[E](t, v, 0)
}
