package httpapi

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"checkmate/internal/adapter/bcrypt"
	"checkmate/internal/adapter/ntfy"
	"checkmate/internal/adapter/sqlite"
	"checkmate/internal/adapter/webauthn"
	"checkmate/internal/app"
	"checkmate/internal/domain"
)

type client struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
}

// refused is a position that the engine cannot handle.
const refused = "4k3/8/8/8/8/8/4P3/4K3 w - - 0 77"

// lazy is an engine that always plays the first legal move and sees no advantage.
type lazy struct{}

func (lazy) Search(_ context.Context, start string, moves []string, _ int, _ time.Duration) (domain.Evaluation, error) {
	if start == refused {
		return domain.Evaluation{}, errors.New("stockfish ended")
	}
	g := domain.Game{Start: start, Moves: moves}
	legal, err := g.LegalMoves()
	if err != nil || len(legal) == 0 {
		return domain.Evaluation{}, err
	}
	return domain.Evaluation{Best: legal[0], Line: legal[0]}, nil
}

func newServer(t *testing.T) *client {
	store, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	core, err := app.New(app.Adapters{
		Store: store, Hasher: bcrypt.Hasher{Cost: 4}, Verifier: webauthn.Verifier{}, Ntfy: ntfy.Client{Server: "https://ntfy.example.com"},
		Opponent: lazy{}, Analyst: lazy{}, Now: time.Now, Hurry: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := core.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(core.Stop)
	config := Config{Version: "v1.2.3", SessionLifetime: time.Hour, SecureCookie: SecureAuto}
	return &client{t: t, h: New(core, []byte("test secret"), config, http.NotFoundHandler())}
}

type obj = map[string]any

const testOrigin = "https://example.com" // the host of httptest requests

// call sends a request and fails the test unless the status matches.
func (c *client) call(status int, method, path string, body any) obj {
	c.t.Helper()
	data, _ := json.Marshal(body)
	r := httptest.NewRequest(method, "/api"+path, bytes.NewReader(data))
	r.Header.Set("Origin", testOrigin)
	if c.cookie != nil {
		r.AddCookie(c.cookie)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	if w.Code != status {
		c.t.Fatalf("%s %s: status %d, want %d: %s", method, path, w.Code, status, w.Body)
	}
	for _, k := range w.Result().Cookies() {
		c.cookie = k
	}
	var out any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		c.t.Fatal(err)
	}
	if m, ok := out.(obj); ok {
		return m
	}
	return obj{"list": out}
}

// signup registers a user and returns their own client and id.
func (c *client) signup(name string) (*client, int) {
	c.t.Helper()
	u := &client{t: c.t, h: c.h}
	return u, id(u.call(200, "POST", "/register", obj{"username": name, "password": "password1"}))
}

func id(o obj) int { return int(o["id"].(float64)) }

func length(v any) int { return len(v.([]any)) }

func first(v any) obj { return v.([]any)[0].(obj) }

// friends returns two people who can play each other. Anna is admin.
func friends(t *testing.T) (s, anna, bob *client, annaID, bobID int) {
	s = newServer(t)
	anna, annaID = s.signup("anna")
	anna.call(200, "PUT", "/admin/registration", obj{"mode": "open"})
	bob, bobID = s.signup("bob")
	anna.call(200, "POST", "/friends", obj{"username": "BOB"})
	bob.call(200, "POST", fmt.Sprintf("/friends/%d/accept", annaID), nil)
	return
}

// play starts a game in which Anna is White.
func play(anna, bob *client, bobID int, settings obj) string {
	settings["user"], settings["color"] = bobID, "white"
	anna.call(200, "POST", "/challenges", settings)
	challenge := id(first(bob.call(200, "GET", "/lobby", nil)["challenges"]))
	anna.call(404, "POST", fmt.Sprintf("/challenges/%d/accept", challenge), nil) // only Bob can
	return fmt.Sprintf("/games/%v", bob.call(200, "POST", fmt.Sprintf("/challenges/%d/accept", challenge), nil)["game"])
}

func moves(game string, white, black *client, list string) {
	for i, m := range strings.Fields(list) {
		c := white
		if i%2 == 1 {
			c = black
		}
		c.call(200, "POST", game+"/moves", obj{"move": m, "ply": i})
	}
}

func TestInvitesAndRoles(t *testing.T) {
	s := newServer(t)
	admin, adminID := s.signup("admin")
	s.call(400, "POST", "/register", obj{"username": "bob", "password": "password1"})
	token := admin.call(200, "POST", "/invites", nil)["token"]
	s.call(400, "POST", "/register", obj{"username": "bob", "password": "short", "invite": token}) // does not use it up
	bob := &client{t: t, h: s.h}
	u := bob.call(200, "POST", "/register", obj{"username": "bob", "password": "password1", "invite": token})
	if u["role"] != "user" || u["rating"] != 1200.0 {
		t.Errorf("%v", u)
	}
	s.call(400, "POST", "/register", obj{"username": "eve", "password": "password1", "invite": token})
	bobPath := fmt.Sprintf("/admin/users/%d", id(u))

	bob.call(403, "POST", "/invites", nil)
	bob.call(403, "GET", "/invites", nil)
	bob.call(403, "GET", "/admin", nil)
	bob.call(403, "PUT", bobPath+"/role", obj{"role": "admin"})
	admin.call(400, "PUT", bobPath+"/role", obj{"role": "king"})
	admin.call(200, "PUT", bobPath+"/role", obj{"role": "inviter"})
	admin.call(400, "PUT", "/admin/invites", obj{"days": 0, "uses": 1})
	admin.call(200, "PUT", "/admin/invites", obj{"days": 3, "uses": 2})
	token = bob.call(200, "POST", "/invites", nil)["token"]
	bob.call(403, "GET", "/admin", nil)
	for _, name := range []string{"eve", "mia"} {
		s.call(200, "POST", "/register", obj{"username": name, "password": "password1", "invite": token})
	}
	s.call(400, "POST", "/register", obj{"username": "tom", "password": "password1", "invite": token})
	if m := admin.call(200, "GET", "/admin", nil)["users"].([]any)[2].(obj); m["invited_by"] != "bob" {
		t.Errorf("%v", m)
	}

	// An inviter sees and revokes only their own.
	admin.call(200, "POST", "/invites", nil)
	bob.call(200, "POST", "/invites", nil)
	if own, all := bob.call(200, "GET", "/invites", nil)["list"], admin.call(200, "GET", "/invites", nil)["list"]; length(own) != 1 || length(all) != 2 {
		t.Errorf("own: %v, all: %v", own, all)
	}
	foreign := id(first(admin.call(200, "GET", "/invites", nil)["list"]))
	bob.call(404, "DELETE", fmt.Sprintf("/invites/%d", foreign), nil)
	admin.call(200, "DELETE", fmt.Sprintf("/invites/%d", foreign), nil)

	// The last admin stays.
	self := fmt.Sprintf("/admin/users/%d", adminID)
	admin.call(409, "PUT", self+"/role", obj{"role": "user"})
	admin.call(409, "PUT", self+"/blocked", obj{"blocked": true})
	admin.call(409, "DELETE", self, nil)
	admin.call(409, "DELETE", "/me", obj{"password": "password1"})
	admin.call(200, "PUT", bobPath+"/role", obj{"role": "admin"})
	admin.call(200, "PUT", self+"/role", obj{"role": "user"})
}

func TestBlockedUsersAreOut(t *testing.T) {
	s, anna, bob, _, bobID := friends(t)
	path := fmt.Sprintf("/admin/users/%d", bobID)
	reset := anna.call(200, "POST", path+"/reset", nil)["token"]
	anna.call(200, "PUT", path+"/blocked", obj{"blocked": true})
	bob.call(401, "GET", "/lobby", nil)
	s.call(403, "POST", "/login", obj{"username": "bob", "password": "password1"})
	s.call(401, "POST", "/login", obj{"username": "bob", "password": "guess"}) // tells strangers nothing
	s.call(403, "POST", "/reset", obj{"token": reset, "password": "password2"})
	anna.call(200, "PUT", path+"/blocked", obj{"blocked": false})
	s.call(200, "POST", "/login", obj{"username": "bob", "password": "password1"})
}

func TestFriends(t *testing.T) {
	s := newServer(t)
	anna, annaID := s.signup("anna")
	anna.call(200, "PUT", "/admin/registration", obj{"mode": "open"})
	bob, bobID := s.signup("bob")
	eve, _ := s.signup("eve")

	anna.call(404, "POST", "/friends", obj{"username": "nobody"})
	anna.call(404, "POST", "/friends", obj{"username": "anna"})
	anna.call(200, "POST", "/friends", obj{"username": "bob"})
	anna.call(409, "POST", "/friends", obj{"username": "bob"})
	anna.call(404, "POST", fmt.Sprintf("/friends/%d/accept", bobID), nil) // not hers to accept
	anna.call(403, "POST", "/challenges", obj{"user": bobID})
	bob.call(404, "GET", fmt.Sprintf("/users/%d", annaID), nil)
	bob.call(200, "POST", "/friends", obj{"username": "anna"}) // asking back accepts
	if f := first(anna.call(200, "GET", "/lobby", nil)["friends"]); f["state"] != "friend" || f["username"] != "bob" {
		t.Errorf("%v", f)
	}
	bob.call(200, "GET", fmt.Sprintf("/users/%d", annaID), nil)
	eve.call(404, "GET", fmt.Sprintf("/users/%d", annaID), nil)

	anna.call(200, "POST", "/challenges", obj{"user": bobID, "rated": true})
	bob.call(200, "DELETE", fmt.Sprintf("/friends/%d", annaID), nil)
	if l := anna.call(200, "GET", "/lobby", nil); length(l["friends"]) != 0 || length(l["challenges"]) != 0 {
		t.Errorf("%v", l)
	}
}

func TestWholeGame(t *testing.T) {
	s, anna, bob, annaID, bobID := friends(t)
	eve, _ := s.signup("eve")
	game := play(anna, bob, bobID, obj{"rated": true})

	bob.call(409, "POST", game+"/moves", obj{"move": "e7e5", "ply": 0})
	anna.call(400, "POST", game+"/moves", obj{"move": "e2e5", "ply": 0})
	moves(game, anna, bob, "f2f3 e7e5")
	anna.call(409, "POST", game+"/moves", obj{"move": "f2f3", "ply": 0}) // sent twice
	eve.call(404, "GET", game, nil)
	eve.call(404, "POST", game+"/resign", nil)
	eve.call(404, "POST", game+"/messages", obj{"text": "hi", "ply": 0})
	bob.call(200, "POST", game+"/messages", obj{"text": " risky ", "ply": 1})
	bob.call(400, "POST", game+"/messages", obj{"text": "future", "ply": 3})

	// Nothing about the analysis while it runs.
	anna.call(409, "GET", game+"/analysis", nil)
	if g := anna.call(200, "GET", game, nil); g["result"] != "" || strings.Contains(fmt.Sprint(g), "analysed") {
		t.Errorf("%v", g)
	}

	anna.call(200, "POST", game+"/moves", obj{"move": "g2g4", "ply": 2})
	bob.call(200, "POST", game+"/moves", obj{"move": "d8h4", "ply": 3})
	g := anna.call(200, "GET", game, nil)
	if g["result"] != "0-1" || g["reason"] != "checkmate" || g["white"].(obj)["change"] != -20.0 || g["me"] != "white" {
		t.Errorf("%v", g)
	}
	if m := first(g["messages"]); m["text"] != "risky" || m["ply"] != 1.0 {
		t.Errorf("%v", m)
	}
	p := bob.call(200, "GET", fmt.Sprintf("/users/%d", bobID), nil)
	if p["rating"] != 1220.0 || p["won"] != 1.0 || length(p["ratings"]) != 1 {
		t.Errorf("%v", p)
	}

	// Friends of a player see finished games, but not the chat.
	eve.call(404, "GET", game, nil)
	eve.call(200, "POST", "/friends", obj{"username": "anna"})
	anna.call(200, "POST", "/friends", obj{"username": "eve"})
	if g = eve.call(200, "GET", game, nil); length(g["messages"]) != 0 || g["me"] != "" {
		t.Errorf("%v", g)
	}
	if l := eve.call(200, "GET", fmt.Sprintf("/games?user=%d", annaID), nil); length(l["games"]) != 1 || l["more"] != false {
		t.Errorf("%v", l)
	}
	eve.call(404, "GET", fmt.Sprintf("/games?user=%d", bobID), nil)
	if pgn := eve.call(200, "GET", game+"/pgn", nil)["pgn"].(string); !strings.Contains(pgn, "2. g4 Qh4# 0-1") {
		t.Error(pgn)
	}

	// The analysis has worked in the background.
	deadline := time.Now().Add(10 * time.Second)
	for {
		a := eve.call(200, "GET", game+"/analysis", nil)
		if length(a["evaluations"]) == 5 {
			if a["evaluations"].([]any)[4].(obj)["mate"] != -1.0 {
				t.Errorf("%v", a)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("%v", a)
		}
		time.Sleep(10 * time.Millisecond)
	}

	// What the best play would have been, for the same people.
	if l := eve.call(200, "GET", game+"/line?ply=2", nil); length(l["moves"]) != 2 {
		t.Errorf("%v", l)
	}
	eve.call(404, "GET", game+"/line?ply=4", nil) // checkmate
	eve.call(404, "GET", game+"/line?ply=-1", nil)
	eve.call(404, "GET", game+"/line?ply=5", nil)
	eve.call(400, "GET", game+"/line", nil)

	// A rematch swaps the colors and starts when both want it.
	if r := anna.call(200, "POST", game+"/rematch", nil); r["game"] != 0.0 {
		t.Errorf("%v", r)
	}
	again := bob.call(200, "POST", game+"/rematch", nil)["game"]
	if g = anna.call(200, "GET", fmt.Sprintf("/games/%v", again), nil); g["me"] != "black" {
		t.Errorf("%v", g)
	}
}

func TestOnlyOneTimedGame(t *testing.T) {
	_, anna, bob, annaID, bobID := friends(t)
	game := play(anna, bob, bobID, obj{"initial": 300, "increment": 3})
	timed := obj{"user": bobID, "initial": 60}
	anna.call(409, "POST", "/challenges", timed)
	bob.call(409, "POST", "/games", obj{"elo": 1500, "initial": 60})
	play(anna, bob, bobID, obj{}) // any number without a limit
	bob.call(200, "POST", game+"/abort", nil)
	anna.call(200, "POST", "/challenges", timed)
	bob.call(400, "POST", "/challenges", obj{"user": annaID, "initial": 59})
}

func TestEngineGame(t *testing.T) {
	s := newServer(t)
	anna, _ := s.signup("anna")
	anna.call(400, "POST", "/games", obj{"elo": 1319, "rated": true})
	anna.call(400, "POST", "/games", obj{"elo": 300})
	game := fmt.Sprintf("/games/%v", anna.call(200, "POST", "/games", obj{"elo": 1500, "color": "black", "rated": true})["game"])
	wait := func(ply int) {
		t.Helper()
		for range 500 {
			if length(anna.call(200, "GET", game, nil)["moves"]) == ply {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("no move")
	}
	wait(1)
	anna.call(200, "POST", game+"/moves", obj{"move": "e7e5", "ply": 1})
	wait(3)
	anna.call(409, "POST", game+"/draw", nil)
	anna.call(200, "POST", game+"/resign", nil)
	if g := anna.call(200, "GET", game, nil); g["black"].(obj)["change"] != -6.0 || g["white"].(obj)["id"] != 0.0 {
		t.Errorf("%v", g)
	}
}

func TestTrainer(t *testing.T) {
	s := newServer(t)
	anna, _ := s.signup("anna")
	anna.call(400, "POST", "/games", obj{"elo": 1500, "trainer": true, "rated": true})
	id := anna.call(200, "POST", "/games", obj{"elo": 1500, "trainer": true, "color": "white"})["game"]
	game := fmt.Sprintf("/games/%v", id)
	evaluated := func(positions int) []any {
		t.Helper()
		for range 500 {
			if e := anna.call(200, "GET", game+"/analysis", nil)["evaluations"].([]any); len(e) == positions {
				return e
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("no analysis")
		return nil
	}
	best := func(e any) any { return e.(obj)["best"] }

	if e := evaluated(1); best(e[0]) != "" {
		t.Errorf("tells what to play: %v", e)
	}
	for level, want := range []string{"map[about:develop from: move:]", "map[about:develop from:b1 move:]", "map[about:develop from:b1 move:b1a3]"} {
		h := anna.call(200, "GET", fmt.Sprintf("%s/hint?level=%d", game, level+1), nil)
		if got := fmt.Sprint(h); got != want {
			t.Errorf("hint %d: %s, want %s", level+1, got, want)
		}
	}
	anna.call(200, "POST", game+"/moves", obj{"move": "e2e4", "ply": 0})
	if e := evaluated(3); best(e[0]) == "" || best(e[2]) != "" {
		t.Errorf("got %v", e)
	}
	anna.call(200, "POST", game+"/takeback", nil)
	if e := evaluated(1); best(e[0]) != "" {
		t.Errorf("after taking back: %v", e)
	}
	anna.call(409, "POST", game+"/takeback", nil)
	anna.call(200, "POST", game+"/moves", obj{"move": "d2d4", "ply": 0})
	evaluated(3)
	anna.call(200, "POST", game+"/resign", nil)
	anna.call(409, "POST", game+"/takeback", nil)
	if e := evaluated(3); best(e[2]) == "" {
		t.Errorf("hides the best move after the end: %v", e)
	}
	again := fmt.Sprintf("/games/%v", anna.call(200, "POST", game+"/rematch", nil)["game"])
	if g := anna.call(200, "GET", again, nil); g["trainer"] != true {
		t.Errorf("rematch without the trainer: %v", g)
	}

	normal := fmt.Sprintf("/games/%v", anna.call(200, "POST", "/games", obj{"elo": 1500})["game"])
	anna.call(409, "GET", normal+"/analysis", nil)
	anna.call(409, "GET", normal+"/line?ply=0", nil)
	anna.call(409, "POST", normal+"/takeback", nil)
	anna.call(409, "GET", normal+"/hint?level=3", nil)
}

func TestDeletedUserLosesRunningGames(t *testing.T) {
	s, anna, bob, _, bobID := friends(t)
	game := play(anna, bob, bobID, obj{"rated": true})
	bob.call(200, "POST", game+"/messages", obj{"text": "bye", "ply": 0})
	bob.call(403, "DELETE", "/me", obj{"password": "wrong"})
	bob.call(200, "DELETE", "/me", obj{"password": "password1"})
	g := anna.call(200, "GET", game, nil)
	black := g["black"].(obj)
	if g["result"] != "1-0" || black["name"] != "" || black["deleted"] != true || length(g["messages"]) != 0 {
		t.Errorf("%v", g)
	}
	if l := anna.call(200, "GET", "/lobby", nil); length(l["friends"]) != 0 {
		t.Errorf("%v", l)
	}
	anna.call(200, "POST", game+"/messages", obj{"text": "?", "ply": 0})
	s.signup("bob") // the name is free again
}

func TestOnboarding(t *testing.T) {
	s := newServer(t)
	anna, _ := s.signup("anna")
	step := func() any { return anna.call(200, "GET", "/status", nil)["user"].(obj)["onboarding"] }
	if step() != "features" {
		t.Errorf("a new user starts with %v", step())
	}
	anna.call(200, "PUT", "/me/onboarding", obj{"step": "style"})
	anna.call(400, "PUT", "/me/onboarding", obj{"step": "other"})
	anna.call(400, "PUT", "/me/onboarding", obj{})
	anna.call(200, "PUT", "/me/muted", obj{"kinds": []string{"chat"}}) // other changes keep it
	if step() != "style" {
		t.Errorf("went on with %v", step())
	}
	anna.call(200, "PUT", "/me/onboarding", obj{"step": ""})
	if step() != "" {
		t.Errorf("still at %v", step())
	}
}

func TestNotificationSettings(t *testing.T) {
	s := newServer(t)
	anna, _ := s.signup("anna")
	anna.call(400, "PUT", "/me/muted", obj{"kinds": []string{"test"}})
	if u := anna.call(200, "PUT", "/me/muted", obj{"kinds": []string{"turn", "chat"}}); length(u["muted"]) != 2 {
		t.Errorf("%v", u)
	}
	url := anna.call(200, "PUT", "/me/ntfy", obj{"locale": "de"})["ntfy"].(string)
	if !strings.HasPrefix(url, "https://ntfy.example.com/checkmate-") || len(url) < 60 {
		t.Error(url)
	}
	if again := anna.call(200, "PUT", "/me/ntfy", obj{"locale": "en"})["ntfy"]; again != url {
		t.Error("the topic changed with the language")
	}
	if u := anna.call(200, "DELETE", "/me/ntfy", nil); u["ntfy"] != "" {
		t.Errorf("%v", u)
	}
}

func TestEvents(t *testing.T) {
	_, anna, bob, _, bobID := friends(t)
	server := httptest.NewServer(anna.h)
	defer server.Close()
	r, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+"/api/events", http.NoBody)
	if response, err := http.DefaultClient.Do(r); err != nil || response.StatusCode != 401 {
		t.Fatalf("%v, %v", response, err)
	}
	r.AddCookie(anna.cookie)
	response, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	lines := bufio.NewScanner(response.Body)
	lines.Scan() // the greeting, after which nothing gets lost
	game := play(anna, bob, bobID, obj{})
	var got string
	for !strings.Contains(got, "started") && lines.Scan() {
		got += lines.Text() + "\n"
	}
	if want := fmt.Sprintf(`{"kind":"started","game":%s}`, strings.TrimPrefix(game, "/games/")); !strings.Contains(got, want) {
		t.Error(got)
	}
}

func TestImport(t *testing.T) {
	_, anna, bob, annaID, _ := friends(t)
	anna.call(400, "POST", "/games/import", obj{"moves": []string{"e2e5"}})
	anna.call(400, "POST", "/games/import", obj{"start": "8/8/8/8/8/8/8/8 w - - 0 1"})
	game := fmt.Sprintf("/games/%v", anna.call(200, "POST", "/games/import", obj{"moves": []string{"f2f3", "e7e5", "g2g4", "d8h4"}})["game"])
	var last any
	for range 500 {
		if e := anna.call(200, "GET", game+"/analysis", nil)["evaluations"].([]any); len(e) == 5 {
			last = e[4].(obj)["mate"]
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if last != -1.0 {
		t.Errorf("mate in the last position: %v", last)
	}
	if g := anna.call(200, "GET", game, nil); g["reason"] != "imported" || g["me"] != "" || g["white"].(obj)["id"] != 0.0 {
		t.Errorf("%v", g)
	}
	anna.call(200, "GET", game+"/pgn", nil)
	anna.call(200, "GET", game+"/line?ply=1", nil)
	anna.call(404, "POST", game+"/rematch", nil)
	anna.call(404, "POST", game+"/messages", obj{"text": "?", "ply": 0})
	bob.call(200, "GET", game, nil) // as any finished game of a friend
	list := fmt.Sprintf("/games?user=%d", annaID)
	if l := anna.call(200, "GET", list, nil); length(l["games"]) != 1 {
		t.Errorf("%v", l)
	}
	if p := anna.call(200, "GET", fmt.Sprintf("/users/%d", annaID), nil); p["won"] != 0.0 || p["lost"] != 0.0 || p["drawn"] != 0.0 {
		t.Errorf("counts as a game: %v", p)
	}

	fen := "4k3/8/8/8/8/8/4P3/4K3 b - - 0 30"
	anna.call(400, "POST", "/games", obj{"elo": 1500, "start": fen, "rated": true})
	anna.call(409, "POST", "/games", obj{"elo": 1500, "start": "4k3/8/8/8/8/8/8/4K3 w - - 0 1"}) // nobody can win
	id := anna.call(200, "POST", "/games", obj{"elo": 1500, "start": fen, "trainer": true, "color": "white"})["game"]
	for range 500 {
		if g := anna.call(200, "GET", fmt.Sprintf("/games/%v", id), nil); length(g["moves"]) == 1 && g["start"] == fen {
			anna.call(200, "POST", fmt.Sprintf("/games/%v/moves", id), obj{"move": "e2e4", "ply": 1})
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("the engine did not begin")
}

func TestImportsDoNotBlockTheAnalysis(t *testing.T) {
	s := newServer(t)
	anna, _ := s.signup("anna")
	for range domain.MaxImports {
		anna.call(200, "POST", "/games/import", obj{"start": refused})
	}
	anna.call(409, "POST", "/games/import", obj{"start": refused})
	game := fmt.Sprintf("/games/%v", anna.call(200, "POST", "/games", obj{"elo": 1500, "trainer": true, "color": "white"})["game"])
	for range 500 {
		if length(anna.call(200, "GET", game+"/analysis", nil)["evaluations"]) == 1 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("the analysis is stuck")
}
