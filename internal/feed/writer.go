package feed

import (
	"encoding/json"
	"io"
	"sync"
)

// Writer writes events as NDJSON, one JSON object per line. It is safe for
// concurrent use; lines from different callers never interleave.
type Writer struct {
	mu  sync.Mutex
	enc *json.Encoder
}

// NewWriter returns a Writer on w.
func NewWriter(w io.Writer) *Writer { return &Writer{enc: json.NewEncoder(w)} }

// Write writes each event as one line, in order.
func (w *Writer) Write(evs ...Event) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, ev := range evs {
		if err := w.enc.Encode(ev); err != nil {
			return err
		}
	}
	return nil
}
