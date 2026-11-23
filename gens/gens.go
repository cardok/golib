// Package gens provides gen[eric] helpers for conditional values,
// numeric ranges and iterator sequences.
//
// Use with caution: some helpers perform implicit type conversions
// or materialize iterators into slices.
//
// -----------------------------------------------------------------[ CONDITIONAL ]--
//
// [Ternary] selects one of two values.
// [TernFunc] lazily evaluates one of two functions.
//
// ---------------------------------------------------------------------[ NUMERIC ]--
//
// [Numeric] constrains integer and floating-point types.
// [InRange] constrains a value to a range.
// [IsInRange] tests whether a value belongs to a range.
// [Multiply] multiplies values of different numeric types.
//
// --------------------------------------------------------------------[ ITERATORS ]--
//
// [ValuesIterSeq2] collects iterator values into a slice.
// [IterSeq2Delete] filters iterator entries using a predicate.
package gens

import (
	"cmp"
	"iter"
)

// Ternary is a generic ternary operator.
func Ternary[T any](test bool, a, b T) T {
	if test {
		return a
	}
	return b
}

// Ternary is a generic ternary operator that accepts values or func returning values.
func TernFunc[T any](cond bool, a, b any) T {
	var test any
	if cond {
		test = a
	} else {
		test = b
	}

	switch casted := test.(type) {
	case func() T:
		return casted()
	case T:
		return casted
	}

	var zero T
	return zero
}

// InRange returns the value constrained by given min and max values.
// If too low, returns min, if too high returns max.
func InRange[T cmp.Ordered](min, value, max T) T {
	if value < min {
		return min
	} else if value > max {
		return max
	}
	return value
}

// IsInRange returns true if value is in the [min..max] range.
func IsInRange[T cmp.Ordered](min, value, max T) bool {
	if value < min || max < value {
		return false
	}
	return true
}

// ValuesIterSeq2 filters unmatched items from the iterator.
func ValuesIterSeq2[K, V any](seq iter.Seq2[K, V]) []V {
	var list []V
	for _, v := range seq {
		list = append(list, v)
	}
	return list
}

// IterSeq2Delete returns an iterator that excludes entries
// for which match returns true.
func IterSeq2Delete[K, V any](seq iter.Seq2[K, V], match func(K, V) bool) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for k, v := range seq {
			if !match(k, v) && !yield(k, v) {
				return
			}
		}
	}
}

// Numeric constrains a generic type to any integer or float
type Numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64
}

// Multiply converts a to type B, multiplies it by b, then converts the result to type A.
// e.g. Multiply(int,float) int
func Multiply[A Numeric, B Numeric](a A, b B) A {
	return A(B(a) * b)
}
