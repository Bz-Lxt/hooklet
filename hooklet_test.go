package hooklet

import (
	"errors"
	"strings"
	"testing"
)

func TestRegisterAndRun(t *testing.T) {
	r := New()
	if err := r.Register("echo", func(s string) (string, error) { return s, nil }); err != nil {
		t.Fatal(err)
	}
	got, err := r.Run("echo", "hi")
	if err != nil {
		t.Fatal(err)
	}
	if got != "hi" {
		t.Fatalf("got %q", got)
	}
}

func TestEmptyName(t *testing.T) {
	r := New()
	err := r.Register("", func(s string) (string, error) { return s, nil })
	if !errors.Is(err, ErrEmptyName) {
		t.Fatalf("want ErrEmptyName, got %v", err)
	}
}

func TestDuplicateKeepsFirst(t *testing.T) {
	r := New()
	if err := r.Register("echo", func(s string) (string, error) { return "first", nil }); err != nil {
		t.Fatal(err)
	}
	err := r.Register("echo", func(s string) (string, error) { return "second", nil })
	if !errors.Is(err, ErrDuplicate) {
		t.Fatalf("want ErrDuplicate, got %v", err)
	}
	got, runErr := r.Run("echo", "x")
	if runErr != nil {
		t.Fatal(runErr)
	}
	if got != "first" {
		t.Fatalf("first hook should remain, got %q", got)
	}
}

func TestUnknownHook(t *testing.T) {
	r := New()
	_, err := r.Run("missing", "x")
	if !errors.Is(err, ErrUnknown) {
		t.Fatalf("want ErrUnknown, got %v", err)
	}
}

func TestNamesSorted(t *testing.T) {
	r := New()
	if err := r.Register("b", func(s string) (string, error) { return s, nil }); err != nil {
		t.Fatal(err)
	}
	if err := r.Register("a", func(s string) (string, error) { return s, nil }); err != nil {
		t.Fatal(err)
	}
	got := r.Names()
	if len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("want [a b], got %v", got)
	}
}

func TestUnregisterSilent(t *testing.T) {
	r := New()
	r.Unregister("gone")
	if err := r.Register("upper", func(s string) (string, error) { return strings.ToUpper(s), nil }); err != nil {
		t.Fatal(err)
	}
	r.Unregister("upper")
	if names := r.Names(); len(names) != 0 {
		t.Fatalf("want empty names, got %v", names)
	}
	_, err := r.Run("upper", "hi")
	if !errors.Is(err, ErrUnknown) {
		t.Fatalf("want ErrUnknown after unregister, got %v", err)
	}
}
