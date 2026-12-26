// Package slic provides generic slice wrappers, error accumulators, and functional
// transformation, filtering, and ordering utilities.
//
// # Transformations & Grouping
//
//   - [Cast]: maps a variadic list of S elements into []D via a conversion callback.
//   - [ToMap] and [Group]: indexes items into a map[K]V or map[K][E][V] by extracted key.
//   - [Split] and [CompareFunc]: partitions a slice by predicate or computes symmetric differences.
//
// # Filtering & Lookup
//
//   - [Filter], [FilterEmpty], [Find], and [FirstNonZero]: selects or locates matching elements.
//   - [FilterPrefix] and [FilterValueFunc]: builds composable predicates for struct fields.
//   - [Get] and [MoveDelta] / [MoveDeltaFunc]: supports negative-index access and relative reordering.
//
// # Stateful Wrappers & Error Accumulation
//
//   - [E]: generic slice wrapper with fluent mutation, traversal ([E.Walk], [E.Range]), and filtering methods.
//   - [Errs] and [WithErr]: collects non-nil errors across loops for [errors.Join].
package slic

import (
	"errors"
	"fmt"
	"iter"
	"slices"
	"strings"

	"github.com/cardok/golib/gens"
)

func FirstNonEmpty[T comparable](s ...T) T { return FirstNonZero(s...) }

var ErrNotFound = errors.New("not found")
var ErrOutOfRange = errors.New("index out of range")

// Errs defines a list of error that can append and join them, only if not nil.
type Errs []error

// Err creates a list of error that can append and join them, only if not nil.
//
// Useful for loops with actions that can fail multiple times.
func Err(errs ...error) *Errs {
	e := Errs(errs)
	return &e
}

// Append adds errors to the list, only if not nil.
func (s *Errs) Append(more ...error) *Errs {
	for _, e := range more {
		if e != nil {
			*s = append(*s, e)
		}
	}
	return s
}

// Join returns the wrapped error if any.
func (s *Errs) Join(more ...error) error {
	return errors.Join(*s...)
}

// JoinInfo returns the wrapped error if any, with the number of errors.
func (s *Errs) JoinInfo(more ...error) error {
	if len(*s) > 1 {
		return fmt.Errorf("%d errors\n%w", len(*s), errors.Join(*s...))
	}
	return errors.Join(*s...)
}

type WithErr[T comparable] struct {
	V    E[T]
	Errs Errs
}

// Append adds elements to the list.
func (s *WithErr[T]) Append(v T, e error) *WithErr[T] {
	s.Errs.Append(e)
	if e == nil {
		s.V.Append(v)
	}
	return s
}

// Slices returns the underlying slice.
func (s WithErr[T]) Slices() ([]T, error) { return s.V, s.Errs.Join() }

//
//------------------------------------------------------------------[ slic.E ]--

// E provides generic slices helpers.
type E[T comparable] []T

// New create a generic slice helper.
func New[T comparable](list ...T) E[T] {
	return E[T](list)
}

// Append adds elements to the list.
func (s *E[T]) Append(more ...T) *E[T] {
	*s = append(*s, more...)
	return s
}

// AppendIf adds an elements to the list if cond is true.
func (s *E[T]) AppendIf(cond bool, t T) *E[T] {
	if cond {
		*s = append(*s, t)
	}
	return s
}

// Prepend adds elements at the beginning of the list.
func (s *E[T]) Prepend(pre ...T) *E[T] {
	*s = append(pre, *s...)
	return s
}

// Insert adds an element at given position.
func (s *E[T]) Insert(one T, pos int) error {
	if pos < 0 || s.Len() <= pos {
		return ErrOutOfRange
	}
	*s = append((*s)[:pos+1], (*s)[pos:]...)
	(*s)[pos] = one
	return nil
}

// Remove deletes an element in the list.
func (s *E[T]) Remove(acts ...T) error {
	var errs Errs
	for _, act := range acts {
		idx := slices.Index(*s, act)
		if idx == -1 {
			errs.Append(fmt.Errorf("%w: %v", ErrNotFound, act))
		} else {
			*s = slices.Delete(*s, idx, idx+1)
		}
	}
	return errs.Join()
}

// Clear removes all elements from the list.
func (s *E[T]) Clear() {
	*s = nil
}

// Len returns the size of the slice.
func (s E[T]) Len() int {
	return len(s)
}

func (s E[T]) Get(idx int) T {
	return Get(s, idx)
}

// Index returns the position of the given element.
func (s *E[T]) Index(one T) int {
	for i, test := range *s {
		if one == test {
			return i
		}
	}
	return -1
}

// Slice returns the underlying slice.
func (s E[T]) Slice() []T { return s }

// String prints the slice type and number of items (for fmt convenience.)
func (s *E[T]) String() string {
	var zero T
	return fmt.Sprintf("[]%T=%d", zero, s.Len())
}

func (s E[T]) Contains(t T) bool {
	return !s.Walk(func(test T) bool { return test != t })
}

// FirstNonEmpty returns the first non empty item found. Still defaults to zero.
func (s E[T]) FirstNonEmpty() T {
	var zero T
	for _, item := range s {
		if item != zero {
			return item
		}
	}
	return zero
}

// Find returns the first item to match the test, if any.
func (s E[T]) Find(test func(T) bool) T {
	return Find(test, s...)
}

//
//---------------------------------------------------------------[ RANGE ]--

// Walk ranges over all elements until false is returned.
func (s *E[T]) Walk(call func(T) bool) bool {
	for _, t := range *s {
		v := call(t)
		if !v {
			return false
		}
	}
	return true
}

// Range ranges over all elements.
func (s E[T]) Range(call func(T)) {
	for _, t := range s {
		call(t)
	}
}

//
//---------------------------------------------------------------[ TRANSFORM ]--

// Clone returns a copy of the slice.
// The elements are copied using assignment, so this is a shallow clone.
func (s E[T]) Clone() E[T] {
	if s == nil {
		return nil
	}
	return append(E[T]{}, s...)
}

// Filter returns a new filtered list.
func (s E[T]) Filter(calls ...func(T) bool) E[T] {
	out := E[T]{}
	for _, t := range s {
		ok := true
		for _, call := range calls {
			if !call(t) {
				ok = false
				break
			}
		}
		if ok {
			out.Append(t)
		}
	}
	return out
}

// Filter returns a new list without zero values elements.
func (s E[T]) FilterEmpty() E[T] {
	var zero T
	return s.Filter(func(t T) bool { return t != zero })
}

//
//---------------------------------------------------------------[  ]--

type IterKeyVal iter.Seq2[string, string]

// func (list IterKeyVal) Delete(match func(string, string) bool) IterKeyVal {
// 	return IterDelete[string, string](list, match)
// }

func IterKeys[T, U any](it iter.Seq2[T, U]) []T {
	keys := []T{}
	for name := range it {
		keys = append(keys, name)
	}
	return keys
}

func IterDelete[K, V any](list iter.Seq2[K, V], match func(K, V) bool) iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for k, v := range list {
			if !match(k, v) && !yield(k, v) {
				return
			}
		}
	}
}

//
//---------------------------------------------------------------[ SLICE API ]--

// Append packs one element with a list.
func Append[T any](one T, more ...T) []T {
	return append([]T{one}, more...)
}

// AppendIf adds an elements to the list if cond is true.
func AppendIf[T comparable](s []T, cond bool, t T) []T {
	if cond {
		s = append(s, t)
	}
	return s
}

// CompareFunc compares two slices and returns unmatched for both.
func CompareFunc[T any](la, lb []T, compare func(a, b T) bool) (excessA, excessB []T) {
	for _, a := range la {
		found := false
		for i, b := range lb {
			if compare(a, b) {
				found = true
				lb = append(lb[:i], lb[i+1:]...) // Remove from lb
				break
			}
		}
		if !found {
			excessA = append(excessA, a)
		}
	}
	return excessA, lb
}

// Filter returns a new filtered list.
func Filter[T comparable](s []T, calls ...func(T) bool) []T {
	out := make([]T, 0, len(s))

	for _, t := range s {
		ok := true
		for _, call := range calls {
			if !call(t) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, t)
		}
	}
	return out
}

// Filter returns a new list without zero values elements.
func FilterEmpty[T comparable](s ...T) []T {
	var zero T
	return Filter(s, func(t T) bool { return t != zero })
}

// FirstNonZero returns the first non empty item found. Still defaults to zero.
func FirstNonZero[T comparable](s ...T) T {
	var zero T
	for _, item := range s {
		if item != zero {
			return item
		}
	}
	return zero
}

// Find returns the first item to match the test, if any.
func Find[T any](test func(T) bool, s ...T) T {
	for _, ai := range s {
		if test(ai) {
			return ai
		}
	}
	var zero T
	return zero
}

// Get gets an element in the slice at index.
// If index is negative, its position is relative to the end of list (len+idx)
// Defaults to zero value if out of range.
func Get[T any](s []T, idx int) T {
	if gens.IsInRange(-len(s), idx, -1) {
		return s[len(s)+idx]
	}
	if gens.IsInRange(0, idx, len(s)-1) {
		return s[idx]
	}
	var zero T
	return zero
}

// Prepend adds elements at the beginning of the list.
func Prepend[T any](s []T, pre ...T) []T {
	return append(pre, s...)
}

// Walk ranges over all elements until false is returned.
func Walk[T any](s []T, call func(T) bool) bool {
	for _, t := range s {
		v := call(t)
		if !v {
			return false
		}
	}
	return true
}

func Contains[T comparable](t T, s ...T) bool {
	return !Walk(s, func(test T) bool { return test != t })
}

// Range ranges over all elements.
func Range[T comparable](s []T, call func(T)) {
	for _, t := range s {
		call(t)
	}
}

// Split groups slice items into two groups. First is true.
func Split[T any](s []T, test func(T) bool) (with, without []T) {
	for _, t := range s {
		if test(t) {
			with = append(with, t)
		} else {
			without = append(without, t)
		}
	}
	return
}

//
//-----------------------------------------------------------[ TRANSFORM API ]--

// Cast transform items in a list to another type with a transform func.
func Cast[S, D any](call func(S) D, s ...S) []D {
	list := make([]D, len(s))
	for k, v := range s {
		list[k] = call(v)
	}
	return list
}

// ToMap transform a list to a map with a transform func.
func ToMap[K, V comparable](call func(V) K, s ...V) map[K]V {
	m := map[K]V{}
	for _, v := range s {
		m[call(v)] = v
	}
	return m
}

// Group groups items in an indexed map.
func Group[K, V comparable](call func(V) K, s ...V) map[K]E[V] {
	m := map[K]E[V]{}
	for _, v := range s {
		m[call(v)] = append(m[call(v)], v)
	}
	return m
}

//
//---------------------------------------------------------------[ MIN / MAX ]--

// Largest returns the biggest len of the list.
func Largest[T string](values ...T) T {
	if len(values) == 0 {
		var zero T
		return zero
	}
	largest := values[0]
	size := len(largest)
	for _, v := range values[1:] {
		if len(v) > size {
			largest = v
			size = len(v)
		}
	}
	return largest
}

// Sum calculates the total of any numeric slice
func Sum[T gens.Numeric](slice []T) T {
	var total T
	for _, val := range slice {
		total += val
	}
	return total
}

//
//--------------------------------------------------------------[ MOVE DELTA ]--

// MoveDelta shifts the first occurrence of element 'e' by 'delta' places within 'items'
func MoveDelta[T comparable](e T, delta int, items ...T) []T {
	idx := slices.Index(items, e)
	newIdx := max(0, min(idx+delta, len(items)-1))

	if delta == 0 || idx == -1 || idx == newIdx {
		return items
	}

	item := items[idx]
	items = slices.Delete(items, idx, idx+1)
	return slices.Insert(items, newIdx, item)
}

// MoveDelta shifts the first occurrence of element 'e' by 'delta' places within 'items'
func MoveDeltaFunc[T comparable](compare func(T) bool, delta int, items ...T) []T {
	idx := slices.IndexFunc(items, compare)
	newIdx := max(0, min(idx+delta, len(items)-1))

	if delta == 0 || idx == -1 || idx == newIdx {
		return items
	}

	item := items[idx]
	items = slices.Delete(items, idx, idx+1)
	return slices.Insert(items, newIdx, item)
}

//-----------------------------------------------------------------[ FILTERS ]--

// FilterPrefix matches one of the prefix strings with the func result.
func FilterPrefix[T any](call func(T) string, list ...string) func(T) bool {
	return func(t T) bool {
		for _, prefix := range list {
			if strings.HasPrefix(call(t), prefix) {
				return false
			}
		}
		return true
	}
}

// FilterValueFunc matches a value with the func result.
func FilterValueFunc[T any, V comparable](call func(T) V, toMatch V) func(T) bool {
	return func(t T) bool {
		v := call(t)
		if v == toMatch {
			return true
		}
		return false
	}
}
