package kb

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aphelion-labs/aphelion/internal/hubdb"
)

// dictionary is a word list of the system; the benchmark is skipped without
// it.
const dictionary = "/usr/share/dict/words"

// BenchmarkDictionary measures how long a search takes in a project that
// holds every word of an English dictionary (task 4.1 of change 3; design.md
// D5, "Risks": a slip reads every word of the project). Run it with
//
//	go test -run '^$' -bench Dictionary ./internal/kb/
func BenchmarkDictionary(b *testing.B) {
	text, err := os.ReadFile(dictionary)
	if err != nil {
		b.Skipf("no word list: %v", err)
	}
	all := strings.Fields(string(text))
	root := b.TempDir()
	hub := hubdb.Open(filepath.Join(root, "hub.db"))
	b.Cleanup(func() { _ = hub.Close() })
	k := New(hub, machine, time.Now)
	folder := filepath.Join(root, "dictionary")
	if err := os.Mkdir(folder, 0o755); err != nil {
		b.Fatal(err)
	}
	ctx := context.Background()
	const perNote = 1000
	start := time.Now()
	for i := 0; i < len(all); i += perNote {
		body := strings.Join(all[i:min(i+perNote, len(all))], " ")
		if _, err := k.Write(ctx, WriteRequest{Folder: folder, Caller: claude, Title: "words", Body: body}); err != nil {
			b.Fatal(err)
		}
	}
	b.Logf("%d words in %d notes written in %v", len(all), (len(all)+perNote-1)/perNote, time.Since(start))
	for name, q := range map[string]string{
		"unknown word":     "qzxvbnmkj",
		"slip":             "dictionery",
		"beginning":        "dictio",
		"many beginnings":  "unre",
		"unknown in parts": "qzxv_bnmkj",
		"whole":            "dictionary",
	} {
		b.Run(name, func(b *testing.B) {
			res, err := k.Search(ctx, SearchRequest{Folder: folder, Q: []string{q}})
			if err != nil {
				b.Fatal(err)
			}
			w := res.Words[0].Words[0]
			b.Logf("%s: found %s, %d words used, %d matches", q, w.Found, len(w.As), res.Matches)
			for b.Loop() {
				if _, err := k.Search(ctx, SearchRequest{Folder: folder, Q: []string{q}}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
