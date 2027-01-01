package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"checkmate/internal/domain"
)

const resetTime = 24 * time.Hour

func (a *App) RegistrationMode(ctx context.Context) (domain.RegistrationMode, error) {
	return view(ctx, a, Tx.RegistrationMode)
}

// Password hashing is slow on purpose, so it always happens outside of
// transactions, which run one at a time.

// Register creates a user as far as the registration mode allows it. The first one becomes admin.
func (a *App) Register(ctx context.Context, client, username, password, invite string) (u domain.User, err error) {
	// Check everything once before the slow hashing, so that strangers cannot keep the server busy.
	type admission struct {
		mode   domain.RegistrationMode
		invite domain.Invite
	}
	admitted, err := view(ctx, a, func(tx Tx) (ad admission, err error) {
		ad.mode, ad.invite, err = a.admit(tx, invite)
		return
	})
	if err != nil {
		return
	}
	if err = domain.CheckUsername(username); err != nil {
		return
	}
	if err = domain.CheckPassword(password); err != nil {
		return
	}
	if admitted.mode == domain.RegistrationOpen {
		if err = a.limiter.attempt("register "+client, a.now()); err != nil {
			return
		}
	}
	hash, err := a.hash(ctx, password)
	if err != nil {
		return
	}
	return query(ctx, a, func(tx Tx) (u domain.User, err error) {
		mode, i, err := a.admit(tx, invite) // may have changed while hashing
		if err != nil {
			return
		}
		if _, err = tx.UserByName(username); err == nil {
			return u, domain.ErrUsernameTaken
		} else if !errors.Is(err, domain.ErrNotFound) {
			return
		}
		if mode == domain.RegistrationInvite {
			if err = tx.UseInvite(i.ID); err != nil {
				return
			}
		}
		u = domain.User{Username: username, Role: domain.RoleUser, PasswordHash: hash, Rating: domain.StartRating, Onboarding: domain.OnboardingFeatures, TokenVersion: 1}
		if mode == domain.RegistrationSetup {
			u.Role = domain.RoleAdmin
		}
		u.ID, err = tx.AddUser(u, i.CreatedBy)
		return
	})
}

// SetOnboarding remembers where the actor goes on with the introduction.
func (a *App) SetOnboarding(ctx context.Context, actor Actor, step string) (domain.User, error) {
	if err := domain.CheckOnboarding(step); err != nil {
		return domain.User{}, err
	}
	return a.changeUser(ctx, actor, func(u *domain.User) { u.Onboarding = step })
}

// admit returns the registration mode and the used invite if they let someone in.
func (a *App) admit(tx Tx, invite string) (mode domain.RegistrationMode, i domain.Invite, err error) {
	mode, err = tx.RegistrationMode()
	if err == nil && mode == domain.RegistrationInvite {
		i, err = tx.InviteByToken(hashToken(invite), a.now())
		if errors.Is(err, domain.ErrNotFound) {
			err = domain.ErrBadLink
		}
	}
	return
}

func (a *App) hash(ctx context.Context, password string) (hash string, err error) {
	if busy := a.hashing.do(ctx, func() { hash, err = a.hasher.Hash(password) }); busy != nil {
		return "", busy
	}
	return
}

func (a *App) matches(ctx context.Context, hash, password string) (ok bool, err error) {
	err = a.hashing.do(ctx, func() { ok = a.hasher.Matches(hash, password) })
	return
}

// loginKey limits guesses per client and username. Counting per username alone
// would let strangers lock someone out.
func loginKey(client, username string) string {
	return "login " + client + " " + strings.ToLower(username)
}

func (a *App) Login(ctx context.Context, client, username, password string) (domain.User, error) {
	if domain.CheckUsername(username) != nil {
		return domain.User{}, domain.ErrLogin // cannot exist
	}
	if err := a.limiter.attempt(loginKey(client, username), a.now()); err != nil {
		return domain.User{}, err
	}
	u, err := view(ctx, a, func(tx Tx) (domain.User, error) { return tx.UserByName(username) })
	if errors.Is(err, domain.ErrNotFound) {
		u.PasswordHash = a.dummyHash // same response time as for an existing user
	} else if err != nil {
		return domain.User{}, err
	}
	ok, err := a.matches(ctx, u.PasswordHash, password)
	if err != nil {
		return domain.User{}, err
	}
	if !ok || u.ID == 0 {
		return domain.User{}, domain.ErrLogin
	}
	a.limiter.clear(loginKey(client, username))
	if u.Blocked {
		return domain.User{}, domain.ErrBlocked
	}
	return u, nil
}

// Session is what a client proves to be signed in with.
type Session struct {
	ID           string
	UserID       int64
	TokenVersion int
	ExpiresAt    time.Time
	UserAgent    string // what the browser calls itself
}

// Authenticate returns the user of a session, or ErrLoginRequired if the session has ended.
func (a *App) Authenticate(ctx context.Context, s Session) (domain.User, error) {
	var used time.Time
	u, err := view(ctx, a, func(tx Tx) (domain.User, error) {
		u, err := activeUser(tx, s)
		if err != nil {
			return u, err
		}
		used, err = tx.SessionUsed(s.ID)
		return u, err
	})
	if err != nil || a.now().Sub(used) < usedInterval {
		return u, err
	}
	// Also lists sessions from before there was a list.
	short, cancel := context.WithTimeout(ctx, 500*time.Millisecond) // a slow disk must not hold up reading
	defer cancel()
	if err := a.SaveSession(short, s); errors.Is(err, domain.ErrLoginRequired) {
		return domain.User{}, err
	} else if err != nil {
		slog.Warn("cannot note the use of a session", "error", err) // no reason to refuse the request
	}
	return u, nil
}

func activeUser(tx Tx, s Session) (domain.User, error) {
	u, err := tx.User(s.UserID)
	if errors.Is(err, domain.ErrNotFound) || err == nil && (u.TokenVersion != s.TokenVersion || u.Blocked) {
		return domain.User{}, domain.ErrLoginRequired
	} else if err != nil {
		return u, err
	}
	revoked, err := tx.SessionRevoked(s.ID)
	if err == nil && revoked {
		return domain.User{}, domain.ErrLoginRequired
	}
	return u, err
}

// Logout ends a single session, even if someone copied its token.
func (a *App) Logout(ctx context.Context, s Session) error {
	return a.run(ctx, func(tx Tx) error {
		if err := tx.DeleteExpiredSessions(a.now()); err != nil {
			return err
		}
		return tx.RevokeSession(s.ID, s.ExpiresAt)
	})
}

// ChangePassword returns the user with the new token version.
func (a *App) ChangePassword(ctx context.Context, actor Actor, current, next string) (domain.User, error) {
	confirmed, err := a.confirmPassword(ctx, actor, current)
	if err != nil {
		return confirmed, err
	}
	if err := domain.CheckPassword(next); err != nil {
		return confirmed, err
	}
	hash, err := a.hash(ctx, next)
	if err != nil {
		return confirmed, err
	}
	return query(ctx, a, func(tx Tx) (domain.User, error) {
		u, err := unchanged(tx, confirmed)
		if err != nil {
			return u, err
		}
		return savePassword(tx, u, hash)
	})
}

func (a *App) confirmPassword(ctx context.Context, actor Actor, password string) (domain.User, error) {
	key := confirmKey(actor.UserID)
	if err := a.limiter.attempt(key, a.now()); err != nil {
		return domain.User{}, err
	}
	u, err := view(ctx, a, func(tx Tx) (domain.User, error) { return tx.User(actor.UserID) })
	if err != nil {
		return u, err
	}
	ok, err := a.matches(ctx, u.PasswordHash, password)
	if err != nil {
		return u, err
	}
	if !ok {
		return u, domain.ErrPassword
	}
	a.limiter.clear(key)
	return u, nil
}

// confirmKey is separate from logins, so that a stolen session cannot block those.
func confirmKey(userID int64) string { return fmt.Sprint("confirm ", userID) }

// unchanged reloads a user and fails if their password changed since it was confirmed.
func unchanged(tx Tx, confirmed domain.User) (domain.User, error) {
	u, err := tx.User(confirmed.ID)
	if errors.Is(err, domain.ErrNotFound) || err == nil && u.TokenVersion != confirmed.TokenVersion {
		err = domain.ErrLoginRequired
	}
	return u, err
}

// savePassword also voids any open reset link and empties the list of sessions, which have all ended.
func savePassword(tx Tx, u domain.User, hash string) (domain.User, error) {
	u.SetPassword(hash)
	if err := tx.UpdateUser(u); err != nil {
		return u, err
	}
	if err := tx.DeleteSessionsOf(u.ID); err != nil {
		return u, err
	}
	return u, tx.DeleteReset(u.ID)
}

// ResetPassword also removes all passkeys, so it locks out whoever took over the account.
func (a *App) ResetPassword(ctx context.Context, client, token, password string) (domain.User, error) {
	if err := domain.CheckPassword(password); err != nil {
		return domain.User{}, err
	}
	byToken := func(tx Tx) (domain.User, error) {
		u, err := tx.UserByReset(hashToken(token), a.now())
		if errors.Is(err, domain.ErrNotFound) {
			err = domain.ErrBadLink
		}
		return u, err
	}
	if _, err := view(ctx, a, byToken); err != nil { // before the slow hashing
		return domain.User{}, err
	}
	hash, err := a.hash(ctx, password)
	if err != nil {
		return domain.User{}, err
	}
	u, err := query(ctx, a, func(tx Tx) (domain.User, error) {
		u, err := byToken(tx)
		if err != nil {
			return u, err
		}
		if err := tx.DeletePasskeysOf(u.ID); err != nil {
			return u, err
		}
		if u.Blocked {
			return u, domain.ErrBlocked
		}
		return savePassword(tx, u, hash)
	})
	if err == nil {
		a.limiter.clear(loginKey(client, u.Username))
		a.limiter.clear(confirmKey(u.ID))
	}
	return u, err
}

// DeleteOwnAccount deletes the actor's account after checking the password.
func (a *App) DeleteOwnAccount(ctx context.Context, actor Actor, password string) error {
	confirmed, err := a.confirmPassword(ctx, actor, password)
	if err != nil {
		return err
	}
	return a.deleteUser(ctx, func(tx Tx) (domain.User, error) { return unchanged(tx, confirmed) })
}

// deleteUser resigns running games and removes everything about a user but their finished games.
func (a *App) deleteUser(ctx context.Context, find func(Tx) (domain.User, error)) error {
	var ended []domain.Game
	var affected []int64
	var deleted int64
	err := a.run(ctx, func(tx Tx) error {
		u, err := find(tx)
		if err != nil {
			return err
		}
		if err := keepAnAdmin(tx, u); err != nil {
			return err
		}
		deleted = u.ID
		friends, err := tx.Friends(u.ID)
		if err != nil {
			return err
		}
		for _, f := range friends {
			affected = append(affected, f.ID)
		}
		games, err := tx.RunningGames(u.ID)
		if err != nil {
			return err
		}
		for _, g := range games {
			if !g.Expire(a.now()) {
				if err := g.Resign(g.ColorOf(u.ID), a.now()); err != nil {
					return err
				}
			}
			if err := saveGame(tx, &g); err != nil {
				return err
			}
			ended = append(ended, g)
		}
		return tx.EraseUser(u.ID)
	})
	if err != nil {
		return err
	}
	for _, g := range ended {
		a.gameChanged(g)
		a.notifyEnd(g, deleted)
	}
	a.lobbyChanged(affected...)
	return nil
}

// keepAnAdmin fails if u is the only admin who can log in.
func keepAnAdmin(tx Tx, u domain.User) error {
	if u.Role != domain.RoleAdmin {
		return nil
	}
	users, err := tx.AllUsers()
	if err != nil {
		return err
	}
	for _, other := range users {
		if other.Role == domain.RoleAdmin && !other.Blocked && other.ID != u.ID {
			return nil
		}
	}
	return domain.ErrLastAdmin
}
