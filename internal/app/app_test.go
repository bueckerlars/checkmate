package app_test

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"checkmate/internal/adapter/bcrypt"
	"checkmate/internal/adapter/sqlite"
	"checkmate/internal/adapter/webauthn"
	"checkmate/internal/app"
	"checkmate/internal/domain"
)

// clock is under test control.
type clock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// inbox takes all notifications.
type inbox chan app.Message

func (inbox) URL(topic string) string { return topic }

func (i inbox) Send(_ context.Context, _ string, m app.Message, _ string) error {
	i <- m
	return nil
}

func (i inbox) next(t *testing.T) app.Message {
	t.Helper()
	select {
	case m := <-i:
		return m
	case <-time.After(5 * time.Second):
		t.Fatal("no notification")
		return app.Message{}
	}
}

func (i inbox) empty(t *testing.T) {
	t.Helper()
	select {
	case m := <-i:
		t.Fatalf("unwanted: %+v", m)
	case <-time.After(100 * time.Millisecond):
	}
}

type world struct {
	*app.App
	*clock
	inbox inbox
	store *sqlite.Store
	path  string
	anna  app.Actor // admin
	bob   app.Actor // friend, with ntfy
}

func open(t *testing.T, path string, now *clock, messages inbox) (*app.App, *sqlite.Store) {
	t.Helper()
	store, err := sqlite.Open(t.Context(), path)
	expect(t, err, nil)
	core, err := app.New(app.Adapters{Store: store, Hasher: bcrypt.Hasher{Cost: 4}, Verifier: webauthn.Verifier{}, Ntfy: messages, Now: now.Now})
	expect(t, err, nil)
	expect(t, core.Start(t.Context()), nil)
	t.Cleanup(func() { core.Stop(); _ = store.Close() })
	return core, store
}

func newWorld(t *testing.T) *world {
	w := &world{clock: &clock{now: time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)}, inbox: make(inbox, 50), path: filepath.Join(t.TempDir(), "test.db")}
	w.App, w.store = open(t, w.path, w.clock, w.inbox)
	w.anna = w.register(t, "anna", "")
	invite, err := w.CreateInvite(t.Context(), w.anna)
	expect(t, err, nil)
	w.bob = w.register(t, "bob", invite)
	_, err = w.EnableNtfy(t.Context(), w.bob, "en")
	expect(t, err, nil)
	expect(t, w.AddFriend(t.Context(), w.anna, "bob"), nil)
	// Sent in the background, so it would turn up later among the messages under test.
	if m := w.inbox.next(t); m.Kind != domain.NoteFriend {
		t.Fatalf("%+v", m)
	}
	expect(t, w.AcceptFriend(t.Context(), w.bob, w.anna.UserID), nil)
	return w
}

func (w *world) register(t *testing.T, name, invite string) app.Actor {
	t.Helper()
	u, err := w.Register(t.Context(), "client", name, "password1", invite)
	expect(t, err, nil)
	return app.Actor{UserID: u.ID}
}

// play starts a game in which Anna is White.
func (w *world) play(t *testing.T, initial int) int64 {
	t.Helper()
	settings := domain.Settings{Color: domain.White, Control: domain.Control{Initial: initial}, Rated: true}
	expect(t, w.Challenge(t.Context(), w.anna, w.bob.UserID, settings), nil)
	if m := w.inbox.next(t); m.Kind != domain.NoteChallenge || m.Name != "anna" {
		t.Fatalf("%+v", m)
	}
	lobby, err := w.Lobby(t.Context(), w.bob)
	expect(t, err, nil)
	id, err := w.AcceptChallenge(t.Context(), w.bob, lobby.Challenges[0].ID)
	expect(t, err, nil)
	return id
}

func expect(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("error %v, want %v", got, want)
	}
}

func TestInvitesExpire(t *testing.T) {
	w := newWorld(t)
	invite, err := w.CreateInvite(t.Context(), w.anna)
	expect(t, err, nil)
	w.advance(7*24*time.Hour - time.Second)
	_, err = w.Register(t.Context(), "client", "eve", "short", invite)
	expect(t, err, domain.ErrPasswordLength)
	w.advance(time.Second)
	_, err = w.Register(t.Context(), "client", "eve", "password1", invite)
	expect(t, err, domain.ErrBadLink)
}

func TestChallengesExpire(t *testing.T) {
	w := newWorld(t)
	expect(t, w.Challenge(t.Context(), w.anna, w.bob.UserID, domain.Settings{Control: domain.Control{Initial: 60}}), nil)
	lobby, err := w.Lobby(t.Context(), w.bob)
	expect(t, err, nil)
	w.advance(10 * time.Minute)
	_, err = w.AcceptChallenge(t.Context(), w.bob, lobby.Challenges[0].ID)
	expect(t, err, domain.ErrNotFound)
}

func TestNotifications(t *testing.T) {
	w := newWorld(t)
	id := w.play(t, 0)
	expect(t, w.Move(t.Context(), w.anna, id, "e2e4", 0), nil)
	if m := w.inbox.next(t); m.Kind != domain.NoteTurn || m.Path != "/games/1" {
		t.Errorf("%+v", m)
	}
	expect(t, w.Move(t.Context(), w.bob, id, "e7e5", 1), nil)

	// Nothing for a game that is on the screen, or for what they do not want.
	stream := w.OpenStream(w.bob, id)
	expect(t, w.Say(t.Context(), w.anna, id, 1, "hi"), nil)
	w.inbox.empty(t)
	w.CloseStream(w.bob, stream)
	_, err := w.SetMuted(t.Context(), w.bob, []string{domain.NoteChat})
	expect(t, err, nil)
	expect(t, w.Say(t.Context(), w.anna, id, 1, "hi"), nil)
	w.inbox.empty(t)

	expect(t, w.OfferDraw(t.Context(), w.anna, id), nil)
	if m := w.inbox.next(t); m.Kind != domain.NoteDraw {
		t.Errorf("%+v", m)
	}
	expect(t, w.Resign(t.Context(), w.anna, id), nil)
	if m := w.inbox.next(t); m.Kind != domain.NoteEnd || m.Result != "won" {
		t.Errorf("%+v", m)
	}
}

func TestTimeRunsOutWithoutAnyRequest(t *testing.T) {
	w := newWorld(t)
	id := w.play(t, 60)
	expect(t, w.Move(t.Context(), w.anna, id, "e2e4", 0), nil)
	w.inbox.next(t)
	w.advance(time.Minute) // still free
	expect(t, w.Move(t.Context(), w.bob, id, "e7e5", 1), nil)
	w.advance(59900 * time.Millisecond)
	expect(t, w.Move(t.Context(), w.anna, id, "d2d4", 2), nil) // sets a timer of a real minute
	w.inbox.next(t)
	w.advance(time.Minute + time.Second)
	expect(t, w.Move(t.Context(), w.bob, id, "d7d5", 3), domain.ErrGameOver)
	g, err := w.Game(t.Context(), w.anna, id)
	expect(t, err, nil)
	if g.Result != domain.WhiteWins || g.Reason != domain.ByTime || g.WhiteChange != 20 {
		t.Errorf("%+v", g)
	}
}

func TestRestartKeepsTheClocks(t *testing.T) {
	w := newWorld(t)
	id := w.play(t, 60)
	expect(t, w.Move(t.Context(), w.anna, id, "e2e4", 0), nil)
	expect(t, w.Move(t.Context(), w.bob, id, "e7e5", 1), nil)
	w.advance(20 * time.Second)
	expect(t, w.Move(t.Context(), w.anna, id, "d2d4", 2), nil)
	w.Stop()
	expect(t, w.store.Close(), nil)
	w.advance(time.Hour)

	core, _ := open(t, w.path, w.clock, w.inbox)
	g, err := core.Game(t.Context(), w.bob, id)
	expect(t, err, nil)
	if white, black := g.Clocks(g.Now); !g.Running() || white != 40_000 || black != 60_000 {
		t.Errorf("%s: %d, %d", g.Result, white, black)
	}
	// This time a real timer fires.
	w.advance(59900 * time.Millisecond)
	expect(t, core.Move(t.Context(), w.bob, id, "d7d5", 3), nil)
	w.advance(39900 * time.Millisecond)
	expect(t, core.Move(t.Context(), w.anna, id, "g1f3", 4), nil)
	w.advance(99 * time.Millisecond)
	expect(t, core.OfferDraw(t.Context(), w.bob, id), nil) // sets it to what is left
	w.advance(time.Millisecond)
	for range 500 {
		if g, err = core.Game(t.Context(), w.bob, id); err == nil && !g.Running() {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if g.Result != domain.WhiteWins || g.Reason != domain.ByTime {
		t.Errorf("%s by %s", g.Result, g.Reason)
	}
}

func TestDeletingEndsEveryTrace(t *testing.T) {
	w := newWorld(t)
	id := w.play(t, 0)
	expect(t, w.DeleteUser(t.Context(), w.bob, w.anna.UserID), domain.ErrForbidden)
	expect(t, w.DeleteUser(t.Context(), w.anna, w.bob.UserID), nil)
	g, err := w.Game(t.Context(), w.anna, id)
	expect(t, err, nil)
	if g.Result != domain.WhiteWins || !g.BlackPlayer.Deleted {
		t.Errorf("%+v", g)
	}
	expect(t, w.DeleteUser(t.Context(), w.anna, w.bob.UserID), domain.ErrNotFound)
	expect(t, w.SetRole(t.Context(), w.anna, w.bob.UserID, domain.RoleAdmin), domain.ErrNotFound)
	o, err := w.AdminOverview(t.Context(), w.anna)
	expect(t, err, nil)
	if slices.ContainsFunc(o.Users, func(u domain.User) bool { return u.ID == w.bob.UserID }) {
		t.Error("still listed")
	}
}
