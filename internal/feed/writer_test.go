package feed_test

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/aphelion-labs/aphelion/internal/feed"
)

// TestWriterConcurrentLines writes from several goroutines; run under -race.
// Every line must parse as one JSON object and none may be lost.
func TestWriterConcurrentLines(t *testing.T) {
	const goroutines, perGoroutine = 8, 50
	var buf bytes.Buffer
	w := feed.NewWriter(&buf)
	var wg sync.WaitGroup
	for g := range goroutines {
		wg.Go(func() {
			for i := range perGoroutine {
				s := live(strconv.Itoa(g) + "-" + strconv.Itoa(i))
				s.Name = strings.Repeat("x", i)
				ev := feed.FromSession("m", feed.TypeUpdated, s, t0)
				if err := w.Write(ev, ev); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()

	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if want := goroutines * perGoroutine * 2; len(lines) != want {
		t.Fatalf("got %d lines, want %d", len(lines), want)
	}
	for i, line := range lines {
		var obj map[string]any
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			t.Fatalf("line %d is not one JSON object: %v: %q", i, err, line)
		}
	}
}
