package project

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/aphelion-labs/aphelion/internal/hubdb"
)

// Request is the body of POST /projects/join and POST /projects/leave
// (design.md of change 98, D3). leave reads only Folder.
type Request struct {
	Folder  string `json:"folder"`
	Project string `json:"project"`
	As      string `json:"as"`
}

// Moved is called in the transaction in which the repository with the row
// repo joined or left a project, so that what is stored about several
// repositories follows, or the repository stays where it was.
type Moved func(ctx context.Context, tx *sql.Tx, repo int64) error

// HandleJoin serves POST /projects/join with db.
func HandleJoin(db *hubdb.DB, moved Moved) http.Handler {
	return handle(db, func(ctx context.Context, sqlDB *sql.DB, req Request) (any, error) {
		return join(ctx, sqlDB, req.Folder, req.Project, req.As, moved)
	})
}

// HandleLeave serves POST /projects/leave with db.
func HandleLeave(db *hubdb.DB, moved Moved) http.Handler {
	return handle(db, func(ctx context.Context, sqlDB *sql.DB, req Request) (any, error) {
		return leave(ctx, sqlDB, req.Folder, moved)
	})
}

// Check refuses a request with a name that would not arrive as it is. The
// command calls it before it writes JSON, and the hub after it read it.
func (r Request) Check() error {
	return errors.Join(checkText(r.Folder), checkText(r.Project), checkText(r.As))
}

// handle decodes the request, runs call and answers with its result as
// JSON, or with {"error": "..."}: 400 for invalid input, 409 for a name that
// is taken, 413 for a body over the hub's limit, and 503 with the message of
// the off state when the database cannot be used (D3; requirements "A strong
// message says what is off" and "Requests are limited in size").
func handle(db *hubdb.DB, call func(context.Context, *sql.DB, Request) (any, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req Request
		err := json.NewDecoder(r.Body).Decode(&req)
		if err == nil {
			// What follows the object counts towards the limit too.
			_, err = io.Copy(io.Discard, r.Body)
		}
		if large := (*http.MaxBytesError)(nil); errors.As(err, &large) {
			answer(w, http.StatusRequestEntityTooLarge, errorBody(fmt.Sprintf(
				"the request is larger than %d bytes, the most that the hub reads. Nothing was changed.", large.Limit)))
			return
		}
		if err != nil {
			answer(w, http.StatusBadRequest, errorBody("the body is not a JSON object with folder, project and as: "+err.Error()))
			return
		}
		if err := req.Check(); err != nil {
			answer(w, http.StatusBadRequest, errorBody(err.Error()))
			return
		}
		sqlDB, err := db.SQL()
		var v any
		if err == nil {
			v, err = call(r.Context(), sqlDB, req)
			err = db.Check(err)
		}
		var off *hubdb.OffError
		var ref *refusal
		switch {
		case err == nil:
			answer(w, http.StatusOK, v)
		case errors.As(err, &off):
			answer(w, http.StatusServiceUnavailable, errorBody(off.Answer()))
		case errors.As(err, &ref):
			answer(w, ref.status, errorBody(ref.msg))
		default:
			answer(w, http.StatusInternalServerError, errorBody(err.Error()))
		}
	})
}

func errorBody(msg string) map[string]string { return map[string]string{"error": msg} }

func answer(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
