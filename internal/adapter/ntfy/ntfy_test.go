package ntfy

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"checkmate/internal/app"
)

func TestSend(t *testing.T) {
	var got map[string]any
	status := http.StatusOK
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			t.Error("no token")
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(status)
	}))
	defer server.Close()
	c := Client{Server: server.URL, Token: "secret", App: "https://chess.example.com/"}
	m := app.Message{Kind: "turn", Name: "anna", Path: "/games/3"}
	if err := c.Send(t.Context(), "topic", m, "de"); err != nil {
		t.Fatal(err)
	}
	if got["topic"] != "topic" || got["title"] != "Du bist am Zug" || got["message"] != "anna hat gezogen." || got["click"] != "https://chess.example.com/games/3" {
		t.Errorf("%v", got)
	}
	status = http.StatusTooManyRequests
	if c.Send(t.Context(), "topic", m, "en") == nil {
		t.Error("a refusal went unnoticed")
	}
}
