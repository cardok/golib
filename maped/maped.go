// Package maped provides generic helpers for inspecting and transforming maps.
package maped

import "errors"

var ErrNotFound = errors.New("not found")

//
//-------------------------------------------------------------[ GENERIC MAP ]--

// M defines a generic index of comparable -> any
type M[K comparable, V any] map[K]V

// IsSet returns true if the key K is set.
func (m M[K, V]) IsSet(k K) bool {
	_, ok := m[k]
	return ok
}

// Set sets value V for key K.
func (m M[K, V]) Set(k K, v V) {
	m[k] = v
}

// Get returns the value V for key K.
func (m M[K, V]) Get(k K) V {
	return m[k]
}

// GetE returns the value V for key K or an error if not set.
func (m M[K, V]) GetE(k K) (V, error) {
	v, ok := m[k]
	if !ok {
		return v, ErrNotFound
	}
	return v, nil
}

// With runs a call on an item if its key is found.
func (m M[K, V]) With(key K, call func(V)) {
	With(m, key, call)
}

// Unset removes a ref from the index.
func (m M[K, V]) Unset(k K) error {
	_, e := m.GetE(k)
	if e == nil {
		delete(m, k)
	}
	return e
}

// Clear removes all content from the index.
func (m *M[K, V]) Clear() {
	*m = map[K]V{}
}

//
//---------------------------------------------------------------------[ API ]--

// Wrap wraps a generic map.
func Wrap[K comparable, V any](m map[K]V) M[K, V] {
	return M[K, V](m)
}

// Merge sets values from multiple maps into dest in provided order.
func Merge[K comparable, V any, M ~map[K]V](dest M, list ...M) M {
	for _, item := range list {
		for k, v := range item {
			dest[k] = v
		}
	}
	return dest
}

// With runs a call on an item if its key is found.
func With[K comparable, V any](m map[K]V, key K, call func(V)) {
	v, ok := m[key]
	if ok {
		call(v)
	}
}
