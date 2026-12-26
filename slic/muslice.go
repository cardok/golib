package slic

import (
	"fmt"
	"slices"
	"sync"
)

// Sync defines a generic slice protected by a mutex.
type Sync[T comparable] struct {
	sync.Mutex
	list []T
}

// NewSync creates a generic slice protected by a mutex.
func NewSync[T comparable](list ...T) Sync[T] {
	return Sync[T]{list: list}
}

// InLock acts on the slice with mutex locked.
func (s *Sync[T]) InLock(call func()) {
	s.Lock()
	defer s.Unlock()
	call()
}

// Append adds an element to the slice.
func (s *Sync[T]) Append(more ...T) {
	s.InLock(func() {
		s.list = append(s.list, more...)
	})
}

// Remove removes an element from the slice.
func (s *Sync[T]) Remove(one T) {
	s.InLock(func() {
		for i, test := range s.list {
			if test == one {
				s.list = append(s.list[:i], s.list[i+1:]...)
				break
			}
		}
	})
}

// RemoveID removes an element from the slice.
func (s *Sync[T]) RemoveID(id int) {
	s.InLock(func() {
		s.list = append(s.list[:id], s.list[id+1:]...)
	})
}

// List returns the underlying slice.
func (s *Sync[T]) List() []T {
	s.Lock()
	defer s.Unlock()
	return slices.Clone(s.list)
}

// Cut resize and returns the underlying slice.
func (s *Sync[T]) Cut(begin, len int) []T {
	s.Lock()
	defer s.Unlock()
	s.list = s.list[begin : begin+len]
	return s.list
}

// Len returns the size of the slice.
func (s *Sync[T]) Len() int {
	s.Lock()
	defer s.Unlock()
	return len(s.list)
}

// Clear removes all elements from the list.
func (s *Sync[T]) Clear() { s.InLock(func() { s.list = []T{} }) }

// String prints the slice type and number of items (for fmt convenience.)
func (s *Sync[T]) String() string {
	var zero T
	return fmt.Sprintf("slic.Sync[%T]=%d", zero, s.Len())
}
