package maped_test

import (
	"fmt"

	"github.com/cardok/golib/maped"
)

func Example() {
	m := maped.M[string, int]{} // Generic map.
	m.Set("one", 1)
	m.Set("two", 2)
	m.Set("three", 3)
	m.Unset("two")
	idx := m.Get("three") // has an err to check
	fmt.Println(idx)      // 3
	m.Clear()

	n := maped.M[int, string]{}
	n.Set(1, "one")
	n.With(1, func(s string) { fmt.Println("found", s) })  // found one
	n.With(-1, func(s string) { fmt.Println("found", s) }) //
	_, e := n.GetE(0)
	fmt.Println(e)

	// Direct API.
	o := maped.Merge(
		map[string]bool{"one": true},
		map[string]bool{"one": false, "two": true},
	)
	fmt.Println(o["one"], o["two"]) // false true

	p := map[bool]string{false: "no"}
	maped.Merge(p, map[bool]string{true: "yes"})
	fmt.Println(p[false], p[true]) // no yes

	// Output:
	// 3
	// found one
	// not found
	// false true
	// no yes
}
