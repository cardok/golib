package gens_test

import (
	"cmp"
	"testing"

	"github.com/cardok/golib/gens"

	"go-simpler.org/assert"
	. "go-simpler.org/assert/EF"
)

func TestTernary(t *testing.T) {
	testList(t, map[any]any{
		0:       gens.Ternary(false, 1, 0),
		1:       gens.Ternary(true, 1, 0),
		0.:      gens.Ternary(false, 1., 0.),
		1.:      gens.Ternary(true, 1., 0.),
		"false": gens.Ternary(false, "true", "false"),
		"true":  gens.Ternary(true, "true", "false"),
	})
}
func TestTernFunc(t *testing.T) {
	testList(t, map[any]any{
		0:       gens.TernFunc[int](false, func() int { return 1 }, func() int { return 0 }),
		1:       gens.TernFunc[int](true, func() int { return 1 }, func() int { return 0 }),
		0.:      gens.TernFunc[float64](false, func() float64 { return 1. }, func() float64 { return 0. }),
		1.:      gens.TernFunc[float64](true, func() float64 { return 1. }, func() float64 { return 0. }),
		"false": gens.TernFunc[string](false, func() string { return "true" }, func() string { return "false" }),
		"true":  gens.TernFunc[string](true, func() string { return "true" }, func() string { return "false" }),
	})
}

func TestTernFunc_direct(t *testing.T) {
	testList(t, map[any]any{
		0:       gens.TernFunc[int](false, 1, 0),
		1:       gens.TernFunc[int](true, 1, 0),
		0.:      gens.TernFunc[float64](false, 1., 0.),
		1.:      gens.TernFunc[float64](true, 1., 0.),
		"false": gens.TernFunc[string](false, "true", "false"),
		"true":  gens.TernFunc[string](true, "true", "false"),
	})
}

func TestTernFunc_fail(t *testing.T) {
	assert.Equal[E](t, gens.TernFunc[string](true, 1, 0), "")
}

func testList(t *testing.T, m map[any]any) {
	for exp, got := range m {
		assert.Equal[E](t, got, exp)
	}
}

func TestIsInRange_int(t *testing.T) {
	for _, v := range []struct {
		min, test, max, out int
		ok                  bool
	}{
		{0, -1, 10, 0, false},
		{0, 0, 10, 0, true},
		{0, 5, 10, 5, true},
		{0, 10, 10, 10, true},
		{0, 11, 10, 10, false},
	} {
		testRange(t, "int", v.min, v.test, v.max, v.out, v.ok)
	}
}

func TestIsInRange_uint(t *testing.T) {
	for _, v := range []struct {
		min, test, max, out uint
		ok                  bool
	}{
		{1, 0, 10, 1, false},
		{0, 0, 10, 0, true},
		{0, 5, 10, 5, true},
		{0, 10, 10, 10, true},
		{0, 11, 10, 10, false},
	} {
		testRange(t, "uint", v.min, v.test, v.max, v.out, v.ok)
	}
}

func TestIsInRange_float(t *testing.T) {
	for _, v := range []struct {
		min, test, max, out float64
		ok                  bool
	}{
		{0, -1, 10, 0, false},
		{0, 0, 10, 0, true},
		{0, 5, 10, 5, true},
		{0, 10, 10, 10, true},
		{0, 11, 10, 10, false},
	} {
		testRange(t, "float64", v.min, v.test, v.max, v.out, v.ok)
	}
}

func TestIsInRange_string(t *testing.T) {
	for _, v := range []struct {
		min, test, max, out string
		ok                  bool
	}{
		{"bar", "and", "go", "bar", false},
		{"bar", "bar", "go", "bar", true},
		{"bar", "foo", "go", "foo", true},
		{"bar", "go", "go", "go", true},
		{"bar", "stop", "go", "go", false},
	} {
		testRange(t, "string", v.min, v.test, v.max, v.out, v.ok)
	}
}

func testRange[T cmp.Ordered](t *testing.T, msg string, min, test, max, out T, ok bool) {
	assert.Equal[E](t, gens.IsInRange(min, test, max), ok, "is in range "+msg)
	assert.Equal[E](t, gens.InRange(min, test, max), out, "in range "+msg)
}
