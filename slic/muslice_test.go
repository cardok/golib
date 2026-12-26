package slic_test

import (
	"sync"
	"testing"

	"github.com/cardok/golib/slic"

	"go-simpler.org/assert"
	. "go-simpler.org/assert/EF"
)

func TestNewSync(t *testing.T) {
	l := slic.NewSync("one", "two", "three")
	assert.Equal[E](t, l.List(), []string{"one", "two", "three"}, "new")
	assert.Equal[E](t, l.Len(), 3, "new")
	l.Remove("two")
	assert.Equal[E](t, l.List(), []string{"one", "three"}, "remove")
	l.Clear()
	assert.Equal[E](t, len(l.List()), 0, "clear")
	l.Append("four", "five")
	assert.Equal[E](t, l.List(), []string{"four", "five"}, "append")
}

func TestNewSync_int(t *testing.T) {
	l := slic.NewSync(1, 2, 3, 4, 5)
	assert.Equal[E](t, l.String(), "slic.Sync[int]=5")
}

func TestRace(t *testing.T) {
	nbRout := 1000
	nbAdd := 1000
	wg := sync.WaitGroup{}
	l := slic.NewSync[string]()
	for rout := 0; rout < nbRout; rout++ {
		wg.Add(1)
		go func() {
			for add := 0; add < nbAdd; add++ {
				l.Append("test")
			}
			wg.Done()
		}()
	}
	wg.Wait()
}

func TestSync_Cut(t *testing.T) {
	l := slic.NewSync(1, 2, 3, 4, 5)
	l.Cut(1, 2)
	assert.Equal[E](t, l.List(), []int{2, 3})
}
