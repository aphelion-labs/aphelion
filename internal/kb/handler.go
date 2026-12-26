package kb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/aphelion-labs/aphelion/internal/hubdb"
)

// Handler serves the knowledge calls on the hub's socket as JSON over HTTP
// (design.md of change 3, D7; requirement "Knowledge calls are served by the
// hub"): the calls that store something take a JSON object, the calls that
// read take the parameters of the URL. It does not know what it listens on.
func (k *KB) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("POST /kb/write", handlePost(k.Write))
	mux.Handle("POST /kb/link", handlePost(k.Link))
	mux.Handle("POST /kb/tag", handlePost(k.Tag))
	mux.Handle("POST /kb/supersede", handlePost(k.Supersede))
	mux.Handle("POST /kb/retract", handlePost(k.Retract))
	mux.Handle("GET /kb/node", handleGet(nodeRequest, k.Get))
	mux.Handle("GET /kb/neighbors", handleGet(neighborsRequest, k.Neighbors))
	mux.Handle("GET /kb/search", handleGet(searchRequest, k.Search))
	return mux
}

// handlePost decodes the body into a request, runs call and answers, with
// 413 if the body is over the hub's limit (requirement "Requests are limited
// in size"). It reads the body to its end: what follows the object counts
// towards the limit too, and the server notices only after the end that a
// client has left, which ends the context of the call (requirement "A caller
// that leaves stops its work").
func handlePost[Req, Res any](call func(context.Context, Req) (Res, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req Req
		err := json.NewDecoder(r.Body).Decode(&req)
		if err == nil {
			_, err = io.Copy(io.Discard, r.Body)
		}
		if large := (*http.MaxBytesError)(nil); errors.As(err, &large) {
			reply(w, nil, &Error{http.StatusRequestEntityTooLarge, fmt.Sprintf(
				"the request is larger than %d bytes, the most that the hub reads: store less in one call. Nothing was saved.", large.Limit)})
			return
		}
		if err != nil {
			reply(w, nil, invalid("the body is not a JSON object of the call: %v. Nothing was saved.", err))
			return
		}
		res, err := call(r.Context(), req)
		reply(w, res, err)
	})
}

// handleGet reads a request from the parameters of the URL with parse, runs
// call and answers.
func handleGet[Req, Res any](parse func(url.Values) (Req, error), call func(context.Context, Req) (Res, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		v, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil {
			reply(w, nil, invalid("the parameters of the URL cannot be read: %v.", err))
			return
		}
		req, err := parse(v)
		if err != nil {
			reply(w, nil, err)
			return
		}
		res, err := call(r.Context(), req)
		reply(w, res, ofRead(err))
	})
}

// ofRead is err as a call that reads answers it: the checks that all calls
// share end with what matters only to one that stores something.
func ofRead(err error) error {
	var refused *Error
	if errors.As(err, &refused) {
		return &Error{refused.Status, strings.TrimSuffix(refused.Msg, " Nothing was saved.")}
	}
	return err
}

func nodeRequest(v url.Values) (NodeRequest, error) {
	return NodeRequest{Folder: v.Get("folder"), ID: v.Get("id"), File: v.Get("file"), Name: v.Get("name")}, nil
}

func neighborsRequest(v url.Values) (NeighborsRequest, error) {
	n, err := nodeRequest(v)
	return NeighborsRequest{NodeRequest: n, Label: v.Get("label")}, err
}

// searchRequest reads a search: q and label may be given several times;
// count and start, when given, are whole numbers of at least 1.
func searchRequest(v url.Values) (SearchRequest, error) {
	req := SearchRequest{
		Folder: v.Get("folder"), Q: v["q"], View: v.Get("view"), At: v.Get("at"), Labels: v["label"],
		Repository: v.Get("repository"), File: v.Get("file"), Name: v.Get("name"),
	}
	for _, p := range []struct {
		name string
		to   *int
	}{{"count", &req.Count}, {"start", &req.Start}} {
		if !v.Has(p.name) {
			continue
		}
		n, err := ParsePlace(p.name, v.Get(p.name))
		if err != nil {
			return req, err
		}
		*p.to = n
	}
	return req, nil
}

// reply answers with res as JSON, or with {"error": "..."}: the status of an
// *Error, and 503 with the message of the off state when the database cannot
// be used (D7; requirement "A refused call stores nothing and says why").
func reply(w http.ResponseWriter, res any, err error) {
	var off *hubdb.OffError
	var refused *Error
	switch {
	case err == nil:
		answer(w, http.StatusOK, res)
	case errors.As(err, &off):
		answer(w, http.StatusServiceUnavailable, errorBody(off.Answer()))
	case errors.As(err, &refused):
		answer(w, refused.Status, errorBody(refused.Msg))
	default:
		answer(w, http.StatusInternalServerError, errorBody(err.Error()))
	}
}

func errorBody(msg string) map[string]string { return map[string]string{"error": msg} }

func answer(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
