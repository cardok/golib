// Package fileaccess serializes file access.
package fileaccess

import (
	"sync"
)

var access = sync.Mutex{}

// Logger logs lock state changes.
type Logger interface{ Debug(string, ...any) }

// Lock prevents concurrent access to configuration files.
// [WithLock] usage is preferred. Fast [Unlock] is mandatory otherwise.
func Lock(log Logger) {
	log.Debug("files.Access", "Lock")
	access.Lock()
}

// Unlock releases the lock on configuration files.
func Unlock(log Logger) {
	log.Debug("files.Access", "Unlock")
	access.Unlock()
}

// WithLock executes a function while holding the lock.
func WithLock(log Logger, call func()) {
	access.Lock()
	defer access.Unlock()
	call()
}
