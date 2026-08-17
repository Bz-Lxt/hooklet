package hooklet_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/Bz-Lxt/hooklet"
)

func TestParallelSignupKeepsEveryName(t *testing.T) {
	r := hooklet.New()
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		i := i
		go func() {
			defer wg.Done()
			<-start
			name := fmt.Sprintf("h%d", i)
			if err := r.Register(name, func(s string) (string, error) { return s, nil }); err != nil {
				t.Error(err)
			}
		}()
	}
	close(start)
	wg.Wait()
	names := r.Names()
	if len(names) != n {
		t.Fatalf("got %d names, want %d", len(names), n)
	}
	for i := 0; i < n; i++ {
		name := fmt.Sprintf("h%d", i)
		if _, err := r.Run(name, "x"); err != nil {
			t.Fatalf("run %q: %v", name, err)
		}
	}
}
