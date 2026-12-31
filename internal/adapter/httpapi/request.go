package httpapi

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"checkmate/internal/app"
	"checkmate/internal/domain"
)

// request is one API request with the user who sent it.
type request struct {
	*Server
	w       http.ResponseWriter
	r       *http.Request
	user    domain.User // empty without a valid session
	session app.Session
	actor   app.Actor
}

// handler returns the value to send as JSON.
type handler func(c *request) (any, error)

// written is returned by handlers that have sent the answer themselves.
type written struct{}

var statusByKind = map[domain.Kind]int{
	domain.KindInvalid:         http.StatusBadRequest,
	domain.KindUnauthenticated: http.StatusUnauthorized,
	domain.KindForbidden:       http.StatusForbidden,
	domain.KindNotFound:        http.StatusNotFound,
	domain.KindConflict:        http.StatusConflict,
	domain.KindTooManyRequests: http.StatusTooManyRequests,
	domain.KindUnavailable:     http.StatusServiceUnavailable,
}

const maxBody = 64 << 10

func (s *Server) serve(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start, status := time.Now(), http.StatusOK
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		result, err := h(&request{Server: s, w: w, r: r})
		var known domain.Error
		switch {
		case errors.As(err, &known):
			status = statusByKind[known.Kind]
			writeJSON(w, r, status, map[string]string{"error": known.Code})
		case errors.Is(err, context.Canceled), err != nil && r.Context().Err() != nil: // the database has its own error for it
			status = 499 // the client is gone; nginx uses this code too
		case err != nil:
			slog.Error("request failed", "route", r.Pattern, "error", err)
			status = http.StatusInternalServerError
			writeJSON(w, r, status, map[string]string{"error": "server_error"})
		case result != any(written{}):
			writeJSON(w, r, status, result)
		}
		slog.Debug("request", "route", r.Pattern, "status", status, "duration", time.Since(start))
	}
}

// withSession reads the session of a browser.
func withSession(h handler) handler {
	return func(c *request) (any, error) {
		if err := c.authenticate(); err != nil {
			return nil, err
		}
		return h(c)
	}
}

func writeJSON(w http.ResponseWriter, r *http.Request, status int, v any) {
	h := w.Header()
	h.Set("Content-Type", "application/json")
	h.Set("Cache-Control", "no-store")
	h.Set("Vary", "Accept-Encoding")
	body, err := json.Marshal(v)
	if err != nil {
		slog.Error("cannot encode the response", "route", r.Pattern, "error", err)
		status, body = http.StatusInternalServerError, []byte(`{"error":"server_error"}`)
	}
	// Small answers fit into one packet anyway.
	if len(body) < 1400 || !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.WriteHeader(status)
		_, _ = w.Write(body) // the client is gone, nobody to tell
		return
	}
	h.Set("Content-Encoding", "gzip")
	w.WriteHeader(status)
	z := gzipWriters.Get().(*gzip.Writer)
	defer gzipWriters.Put(z)
	z.Reset(w)
	_, _ = z.Write(body)
	_ = z.Close()
}

var gzipWriters = sync.Pool{New: func() any {
	z, _ := gzip.NewWriterLevel(nil, gzip.BestSpeed) // only fails for an unknown level
	return z
}}

// decode reads the request body as JSON.
func decode[T any](c *request) (in T, err error) {
	if json.NewDecoder(c.r.Body).Decode(&in) != nil {
		err = domain.ErrInvalid
	}
	return
}

func (c *request) pathID() int64 {
	id, _ := strconv.ParseInt(c.r.PathValue("id"), 10, 64) // 0 never exists
	return id
}
