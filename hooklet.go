package hooklet

import (
	"errors"
	"runtime"
	"sort"
	"sync"
)

var (
	ErrEmptyName = errors.New("hooklet: empty name")
	ErrDuplicate = errors.New("hooklet: duplicate name")
	ErrUnknown   = errors.New("hooklet: unknown hook")
)

// Func is a named in-process hook.
type Func func(string) (string, error)

// Registry keeps named hooks and runs them by name.
type Registry struct {
	mu    sync.Mutex
	hooks map[string]Func
	order []string
}

func New() *Registry {
	return &Registry{hooks: make(map[string]Func)}
}

func (r *Registry) Register(name string, fn Func) error {
	if name == "" {
		return ErrEmptyName
	}
	r.mu.Lock()
	if _, exists := r.hooks[name]; exists {
		r.mu.Unlock()
		return ErrDuplicate
	}
	r.hooks[name] = fn
	cur := r.order
	r.mu.Unlock()
	runtime.Gosched()
	r.mu.Lock()
	r.order = append(cur, name)
	r.mu.Unlock()
	return nil
}

func (r *Registry) Unregister(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.hooks[name]; !exists {
		return
	}
	delete(r.hooks, name)
	kept := make([]string, 0, len(r.order))
	for _, item := range r.order {
		if item != name {
			kept = append(kept, item)
		}
	}
	r.order = kept
}

func (r *Registry) Run(name, input string) (string, error) {
	r.mu.Lock()
	fn, ok := r.hooks[name]
	r.mu.Unlock()
	if !ok {
		return "", ErrUnknown
	}
	return fn(input)
}

func (r *Registry) Names() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, len(r.order))
	copy(out, r.order)
	sort.Strings(out)
	return out
}
