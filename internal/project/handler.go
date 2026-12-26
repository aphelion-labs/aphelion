package project

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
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

// HandleJoin serves POST /projects/join with db.
func HandleJoin(db *hubdb.DB) http.Handler {
	return handle(db, func(ctx context.Context, sqlDB *sql.DB, req Request) (any, error) {
		return join(ctx, sqlDB, req.Folder, req.Project, req.As)
	})
}

// HandleLeave serves POST /projects/leave with db.
func HandleLeave(db *hubdb.DB) http.Handler {
	return handle(db, func(ctx context.Context, sqlDB *sql.DB, req Request) (any, error) {
		return leave(ctx, sqlDB, req.Folder)
	})
}

// Check refuses a request with a name that would not arrive as it is. The
// command calls it before it writes JSON, and the hub after it read it.
func (r Request) Check() error {
	return errors.Join(checkText(r.Folder), checkText(r.Project), checkText(r.As))
}

// handle decodes the request, runs call and answers with its result as
// JSON, or with {"error": "..."}: 400 for invalid input, 404 for a folder
// the hub does not know, 409 for a name that is taken, and 503 with the
// message of the off state when the database cannot be used (D3; requirement
// "A strong message says what is off"). The body has no size limit, because
// only the user's own account can connect (D3, ADR 0017).
func handle(db *hubdb.DB, call func(context.Context, *sql.DB, Request) (any, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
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
