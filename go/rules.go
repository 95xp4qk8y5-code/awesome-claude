// Package rules holds the forms that the rules name.
package rules

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"sync"
	"time"
	"uuid"
)

// Person has an optional age.
type Person struct {
	Name string    `json:"name"`
	Age  *int      `json:"age"`
	Born time.Time `json:"born,omitzero"`
}

// New fills an optional field without a helper.
func New(name string, age int) Person { return Person{Name: name, Age: new(age + 0)} }

// Read opens a file whose name comes from outside.
func Read(dir, name string) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open folder %s: %w", dir, err)
	}
	defer root.Close()
	data, err := root.ReadFile(name)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	return data, nil
}

// PathOf finds the path in an error.
func PathOf(err error) string {
	if pathError, ok := errors.AsType[*fs.PathError](err); ok {
		return pathError.Path
	}
	return ""
}

// All runs f for each value and waits.
func All(values []int, f func(int)) {
	var wg sync.WaitGroup
	for _, value := range values {
		wg.Go(func() { f(value) })
	}
	wg.Wait()
}

// Every calls f until ctx is done.
func Every(ctx context.Context, d time.Duration, f func()) {
	ticker := time.NewTicker(d)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			f()
		}
	}
}

// Server has a route with a method and a value.
func Server(log *slog.Logger) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		log.InfoContext(r.Context(), "item", "id", r.PathValue("id"), "request", uuid.New())
		fmt.Fprint(w, r.PathValue("id"))
	})
	return &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
}

// ByAge sorts people.
func ByAge(people []Person) {
	slices.SortFunc(people, func(a, b Person) int { return cmp.Compare(*a.Age, *b.Age) })
}
