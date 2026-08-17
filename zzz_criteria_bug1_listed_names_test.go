package hooklet_test

import (
	"testing"

	"github.com/Bz-Lxt/hooklet"
)

func TestListedNamesDoNotShareRegistryStorage(t *testing.T) {
	reg := hooklet.New()
	if err := reg.Register("echo", func(s string) (string, error) { return s, nil }); err != nil {
		t.Fatal(err)
	}
	if err := reg.Register("trim", func(s string) (string, error) { return s, nil }); err != nil {
		t.Fatal(err)
	}

	listed := reg.Names()
	if len(listed) < 2 {
		t.Fatalf("expected two registered names, got %v", listed)
	}
	listed[0] = "mutated"
	listed[1] = "also"

	again := reg.Names()
	want := map[string]bool{"echo": true, "trim": true}
	for _, name := range again {
		delete(want, name)
	}
	if len(want) != 0 {
		t.Fatalf("caller edits to the listed names leaked into the registry: %v", again)
	}

	for _, name := range []string{"echo", "trim"} {
		if _, err := reg.Run(name, "x"); err != nil {
			t.Fatalf("Run(%q) after the caller edited the listed names: %v", name, err)
		}
	}
}
