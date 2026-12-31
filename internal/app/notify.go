package app

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"checkmate/internal/domain"
)

// Message is what a notification is about. The service worker and the ntfy adapter put it into words.
type Message struct {
	Kind   string `json:"kind"`             // see domain.NoteTurn and others
	Name   string `json:"name,omitempty"`   // of the other person
	Result string `json:"result,omitempty"` // "won", "drawn", "lost" or "aborted" for the end of a game
	Path   string `json:"path"`             // what a tap opens
}

// PushKey is what a browser needs to accept notifications from this server only.
func (a *App) PushKey() string { return a.push.Key() }

// Subscribe sends push notifications to the device of a session from now on.
func (a *App) Subscribe(ctx context.Context, s Session, p domain.Subscription) error {
	if err := p.Check(); err != nil {
		return err
	}
	return a.run(ctx, func(tx Tx) error {
		if _, err := activeUser(tx, s); err != nil { // may have been logged out a moment ago
			return err
		}
		if err := tx.SaveSubscription(s, p); err != nil {
			return err
		}
		all, err := tx.Subscriptions(s.UserID, a.now())
		if err != nil {
			return err
		}
		for _, old := range all[min(len(all), domain.MaxSubscriptions):] {
			if err := tx.DeleteSubscription(old.ID); err != nil {
				return err
			}
		}
		return nil
	})
}

func (a *App) Unsubscribe(ctx context.Context, s Session) error {
	return a.run(ctx, func(tx Tx) error { return tx.DeleteSubscriptionOf(s.ID) })
}

// TestPush sends a notification to the device of a session and waits until it is on its way.
func (a *App) TestPush(ctx context.Context, s Session) error {
	if err := a.limiter.attempt(fmt.Sprint("push ", s.UserID), a.now()); err != nil {
		return err
	}
	all, err := a.subscriptions(ctx, s.UserID)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(all, func(p domain.Subscription) bool { return p.SessionID == s.ID })
	if i < 0 || a.deliver(ctx, all[i], testMessage) != nil {
		return domain.ErrPush
	}
	return nil
}

var testMessage = Message{Kind: domain.NoteTest, Path: "/settings/notifications"}

// SetMuted chooses which kinds of notifications the actor does not want.
func (a *App) SetMuted(ctx context.Context, actor Actor, kinds []string) (domain.User, error) {
	if err := domain.CheckMuted(kinds); err != nil {
		return domain.User{}, err
	}
	return a.changeUser(ctx, actor, func(u *domain.User) { u.Muted = kinds })
}

func (a *App) changeUser(ctx context.Context, actor Actor, change func(*domain.User)) (domain.User, error) {
	return query(ctx, a, func(tx Tx) (domain.User, error) {
		u, err := tx.User(actor.UserID)
		if err != nil {
			return u, err
		}
		change(&u)
		return u, tx.UpdateUser(u)
	})
}

// EnableNtfy gives the actor a secret topic, or only changes the language if there is one already.
func (a *App) EnableNtfy(ctx context.Context, actor Actor, locale string) (domain.User, error) {
	if len(locale) > 35 {
		return domain.User{}, domain.ErrInvalid
	}
	return a.changeUser(ctx, actor, func(u *domain.User) {
		if u.NtfyTopic == "" {
			u.NtfyTopic = "checkmate-" + strings.ToLower(rand.Text())
		}
		u.NtfyLocale = locale
	})
}

func (a *App) DisableNtfy(ctx context.Context, actor Actor) (domain.User, error) {
	return a.changeUser(ctx, actor, func(u *domain.User) { u.NtfyTopic = "" })
}

// NtfyURL returns where a user subscribes, or nothing while ntfy is off.
func (a *App) NtfyURL(u domain.User) string {
	if u.NtfyTopic == "" {
		return ""
	}
	return a.ntfy.URL(u.NtfyTopic)
}

// TestNtfy sends a notification to the topic of the actor and waits for the answer of the server.
func (a *App) TestNtfy(ctx context.Context, actor Actor) error {
	if err := a.limiter.attempt(fmt.Sprint("ntfy ", actor.UserID), a.now()); err != nil {
		return err
	}
	u, err := view(ctx, a, func(tx Tx) (domain.User, error) { return tx.User(actor.UserID) })
	if err != nil {
		return err
	}
	if u.NtfyTopic == "" {
		return domain.ErrNtfy
	}
	if err := a.ntfy.Send(ctx, u.NtfyTopic, testMessage, u.NtfyLocale); err != nil {
		slog.Warn("ntfy failed", "error", err)
		return domain.ErrNtfy
	}
	return nil
}

func (a *App) subscriptions(ctx context.Context, userID int64) ([]domain.Subscription, error) {
	return view(ctx, a, func(tx Tx) ([]domain.Subscription, error) { return tx.Subscriptions(userID, a.now()) })
}

// notify tells a user something on all their devices without waiting for it. Call it after the transaction.
func (a *App) notify(userID int64, m Message) {
	a.background(func() {
		select {
		case a.pushes <- struct{}{}:
		case <-a.life.Done():
			return
		}
		defer func() { <-a.pushes }()
		// Devices that never answer must not hold up others for long.
		ctx, cancel := context.WithTimeout(a.life, time.Minute)
		defer cancel()
		u, err := view(ctx, a, func(tx Tx) (domain.User, error) { return tx.User(userID) })
		if err != nil {
			slog.Error("cannot load whom to notify", "error", err)
			return
		}
		if slices.Contains(u.Muted, m.Kind) || u.Blocked || u.Deleted {
			return
		}
		if u.NtfyTopic != "" {
			if err := a.ntfy.Send(ctx, u.NtfyTopic, m, u.NtfyLocale); err != nil {
				slog.Warn("ntfy failed", "error", err)
			}
		}
		all, err := a.subscriptions(ctx, userID)
		if err != nil {
			slog.Error("cannot load push subscriptions", "error", err)
			return
		}
		for _, p := range all {
			_ = a.deliver(ctx, p, m) // is logged
		}
	})
}

func (a *App) deliver(ctx context.Context, p domain.Subscription, m Message) error {
	payload, err := json.Marshal(struct {
		Message
		Locale string `json:"locale"`
	}{m, p.Locale})
	if err != nil {
		return err
	}
	err = a.push.Send(ctx, p, payload)
	if errors.Is(err, domain.ErrNotFound) { // switched off in the browser
		return errors.Join(err, a.run(ctx, func(tx Tx) error { return tx.DeleteSubscription(p.ID) }))
	}
	if err != nil {
		slog.Warn("push notification failed", "error", err)
	}
	return err
}
