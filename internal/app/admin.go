package app

import (
	"context"

	"checkmate/internal/domain"
)

// AdminOverview is everything an admin sees. It contains no games.
type AdminOverview struct {
	Registration domain.RegistrationMode
	Rules        domain.InviteRules
	Users        []domain.User
}

func (a *App) AdminOverview(ctx context.Context, actor Actor) (AdminOverview, error) {
	return view(ctx, a, func(tx Tx) (o AdminOverview, err error) {
		if err = requireAdmin(tx, actor); err != nil {
			return
		}
		if o.Registration, err = tx.RegistrationMode(); err != nil {
			return
		}
		if o.Rules, err = tx.InviteRules(); err != nil {
			return
		}
		o.Users, err = tx.AllUsers()
		return
	})
}

// asAdmin runs work in a transaction if the actor is an admin.
func (a *App) asAdmin(ctx context.Context, actor Actor, work func(Tx) error) error {
	return a.run(ctx, func(tx Tx) error {
		if err := requireAdmin(tx, actor); err != nil {
			return err
		}
		return work(tx)
	})
}

func (a *App) SetRegistrationMode(ctx context.Context, actor Actor, mode domain.RegistrationMode) error {
	return a.asAdmin(ctx, actor, func(tx Tx) error {
		if err := mode.Check(); err != nil {
			return err
		}
		return tx.SetRegistrationMode(mode)
	})
}

func (a *App) SetInviteRules(ctx context.Context, actor Actor, rules domain.InviteRules) error {
	return a.asAdmin(ctx, actor, func(tx Tx) error {
		if err := rules.Check(); err != nil {
			return err
		}
		return tx.SetInviteRules(rules)
	})
}

// Invites returns all open invites to an admin, and their own to anyone else who may invite.
func (a *App) Invites(ctx context.Context, actor Actor) ([]domain.Invite, error) {
	return view(ctx, a, func(tx Tx) ([]domain.Invite, error) { return a.invites(tx, actor) })
}

func (a *App) invites(tx Tx, actor Actor) ([]domain.Invite, error) {
	u, err := tx.User(actor.UserID)
	if err != nil {
		return nil, err
	}
	if !u.Role.CanInvite() {
		return nil, domain.ErrForbidden
	}
	all, err := tx.Invites(a.now())
	if err != nil || u.Role == domain.RoleAdmin {
		return all, err
	}
	var own []domain.Invite
	for _, i := range all {
		if i.CreatedBy == u.ID {
			own = append(own, i)
		}
	}
	return own, nil
}

// CreateInvite returns a token for registrations and cleans up old invites.
func (a *App) CreateInvite(ctx context.Context, actor Actor) (string, error) {
	token, hash := newToken()
	return token, a.run(ctx, func(tx Tx) error {
		if _, err := a.invites(tx, actor); err != nil { // checks the role
			return err
		}
		if err := tx.DeleteOldInvites(a.now()); err != nil {
			return err
		}
		rules, err := tx.InviteRules()
		if err != nil {
			return err
		}
		return tx.AddInvite(domain.Invite{
			CreatedBy: actor.UserID, ExpiresAt: a.now().AddDate(0, 0, rules.Days).Unix(), Uses: rules.Uses,
		}, hash)
	})
}

func (a *App) DeleteInvite(ctx context.Context, actor Actor, id int64) error {
	return a.run(ctx, func(tx Tx) error {
		visible, err := a.invites(tx, actor)
		if err != nil {
			return err
		}
		for _, i := range visible {
			if i.ID == id {
				return tx.DeleteInvite(id)
			}
		}
		return domain.ErrNotFound
	})
}

// CreateReset returns a one-time token for a new password. It replaces any earlier one.
func (a *App) CreateReset(ctx context.Context, actor Actor, userID int64) (string, error) {
	token, hash := newToken()
	return token, a.asAdmin(ctx, actor, func(tx Tx) error {
		u, err := existing(tx, userID)
		if err != nil {
			return err
		}
		return tx.SaveReset(u.ID, hash, a.now().Add(resetTime))
	})
}

// existing returns a user who was not deleted.
func existing(tx Tx, id int64) (domain.User, error) {
	u, err := tx.User(id)
	if err == nil && u.Deleted {
		err = domain.ErrNotFound
	}
	return u, err
}

func (a *App) SetRole(ctx context.Context, actor Actor, userID int64, role domain.Role) error {
	return a.asAdmin(ctx, actor, func(tx Tx) error {
		if err := role.Check(); err != nil {
			return err
		}
		u, err := existing(tx, userID)
		if err != nil {
			return err
		}
		if role != domain.RoleAdmin {
			if err := keepAnAdmin(tx, u); err != nil {
				return err
			}
		}
		u.Role = role
		return tx.UpdateUser(u)
	})
}

// SetBlocked logs a user out everywhere and keeps them out, or lets them in again.
func (a *App) SetBlocked(ctx context.Context, actor Actor, userID int64, blocked bool) error {
	return a.asAdmin(ctx, actor, func(tx Tx) error {
		u, err := existing(tx, userID)
		if err != nil {
			return err
		}
		if blocked {
			if err := keepAnAdmin(tx, u); err != nil {
				return err
			}
			if err := tx.DeleteChallengesOf(u.ID); err != nil {
				return err
			}
			if err := tx.DeleteSessionsOf(u.ID); err != nil {
				return err
			}
			u.TokenVersion++
		}
		u.Blocked = blocked
		return tx.UpdateUser(u)
	})
}

func (a *App) DeleteUser(ctx context.Context, actor Actor, userID int64) error {
	return a.deleteUser(ctx, func(tx Tx) (domain.User, error) {
		if err := requireAdmin(tx, actor); err != nil {
			return domain.User{}, err
		}
		return existing(tx, userID)
	})
}
