// Command hub is the real hub for the tests of package mcp, in a process of
// its own as in real life. So it runs without the race detector, with which
// the database takes some twenty times as long (issue #127); the tests of the
// hub and of the knowledge base run their own code with it.
//
// Its arguments are the paths of the database and of the socket and the name
// of the machine. It publishes each list of sessions in its input, answers
// each with why it could not or "", and ends with its input.
package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/aphelion-labs/aphelion/internal/feed"
	"github.com/aphelion-labs/aphelion/internal/hub"
	"github.com/aphelion-labs/aphelion/internal/hubdb"
	"github.com/aphelion-labs/aphelion/internal/kb"
	"github.com/aphelion-labs/aphelion/internal/tickets"
)

func main() {
	db := hubdb.Open(os.Args[1])
	// The files are gone after the test, so nothing waits for the disk. A
	// database that cannot be used stays off, which one test is about.
	if rows, err := db.SQL(); err == nil {
		if _, err := rows.Exec("PRAGMA synchronous = OFF"); err != nil {
			log.Fatal(err)
		}
	}
	h := hub.New(tickets.New(tickets.Options{}), db, kb.New(db, os.Args[3], time.Now))
	ln, err := net.Listen("unix", os.Args[2])
	if err != nil {
		log.Fatal(err)
	}
	go func() { log.Fatal(http.Serve(ln, h.Handler())) }()

	in, out := json.NewDecoder(os.Stdin), json.NewEncoder(os.Stdout)
	for {
		var sessions []feed.Event
		if err := in.Decode(&sessions); errors.Is(err, io.EOF) {
			_ = db.Close()
			return
		} else if err != nil {
			log.Fatal(err)
		}
		problem := ""
		if err := h.Publish(sessions); err != nil {
			problem = err.Error()
		}
		if err := out.Encode(problem); err != nil {
			log.Fatal(err)
		}
	}
}
