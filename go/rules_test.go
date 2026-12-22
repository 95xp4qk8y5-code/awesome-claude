package rules_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"example.com/rules"
)

func TestRead(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"a.txt": "a", "../secret": ""} {
		t.Run(name, func(t *testing.T) {
			got, err := rules.Read(dir, name)
			if string(got) != want || (want == "") != (err != nil) {
				t.Errorf("Read(%q) = %q, %v", name, got, err)
			}
			if err != nil && rules.PathOf(err) == "" {
				t.Errorf("no path in %v", err)
			}
		})
	}
}

func TestEvery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Hour)
		defer cancel()
		var calls atomic.Int64
		rules.Every(ctx, 7*time.Minute, func() { calls.Add(1) })
		if calls.Load() != 8 {
			t.Errorf("calls = %d", calls.Load())
		}
	})
}

func TestServer(t *testing.T) {
	server := httptest.NewServer(rules.Server(slog.New(slog.DiscardHandler)).Handler)
	defer server.Close()
	response, err := server.Client().Get(server.URL + "/items/7")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		t.Error(response.Status)
	}
}

func TestJSON(t *testing.T) {
	data, err := json.Marshal(rules.New("a", 3))
	if err != nil || string(data) != `{"name":"a","age":3}` {
		t.Errorf("%s %v", data, err)
	}
}

func BenchmarkAll(b *testing.B) {
	for b.Loop() {
		rules.All([]int{1, 2, 3}, func(int) {})
	}
}
