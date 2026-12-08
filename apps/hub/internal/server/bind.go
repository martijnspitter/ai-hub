package server

import (
	"fmt"
	"slices"
	"strings"
)

// A late dependency closes a construction cycle: module A needs module B's service, built after A's. A gets a
// late[B] when it is built and B is bound to it right after it exists. A late dependency that is still unbound when
// the wiring is done fails New (binder.check), so a forgotten Bind is a start-up error, never a nil at runtime.
type late[T any] struct {
	name  string
	b     *binder
	value T
	set   bool
}

// binder tracks every late dependency of one New.
type binder struct {
	refs []interface {
		isBound() bool
		refName() string
	}
	skip []string
}

func newLate[T any](b *binder, name string) *late[T] {
	l := &late[T]{name: name, b: b}
	b.refs = append(b.refs, l)
	return l
}

func (l *late[T]) isBound() bool   { return l.set }
func (l *late[T]) refName() string { return l.name }

// Bind sets the dependency. It is called once, while New builds the server.
func (l *late[T]) Bind(v T) {
	if slices.Contains(l.b.skip, l.name) {
		return
	}
	l.value, l.set = v, true
}

// Get returns the bound dependency. check guarantees that it is bound once New returns.
func (l *late[T]) Get() T { return l.value }

// check fails when a late dependency was never bound.
func (b *binder) check() error {
	var missing []string
	for _, r := range b.refs {
		if !r.isBound() {
			missing = append(missing, r.refName())
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("server wiring: late dependencies never bound: %s", strings.Join(missing, ", "))
	}
	return nil
}
