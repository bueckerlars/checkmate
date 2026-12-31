package httpapi

import "checkmate/internal/domain"

func (c *request) clientIP() string { return clientIP(c.r, c.config.TrustedProxies) }

// signIn answers a successful registration, login or reset.
func (c *request) signIn(u domain.User, err error) (any, error) {
	if err != nil {
		return nil, err
	}
	return c.toUser(u), c.startSession(u)
}

func register(c *request) (any, error) {
	in, err := decode[struct{ Username, Password, Invite string }](c)
	if err != nil {
		return nil, err
	}
	return c.signIn(c.app.Register(c.r.Context(), c.clientIP(), in.Username, in.Password, in.Invite))
}

func login(c *request) (any, error) {
	in, err := decode[struct{ Username, Password string }](c)
	if err != nil {
		return nil, err
	}
	return c.signIn(c.app.Login(c.r.Context(), c.clientIP(), in.Username, in.Password))
}

func resetPassword(c *request) (any, error) {
	in, err := decode[struct{ Token, Password string }](c)
	if err != nil {
		return nil, err
	}
	return c.signIn(c.app.ResetPassword(c.r.Context(), c.clientIP(), in.Token, in.Password))
}

func logout(c *request) (any, error) {
	if c.user.ID != 0 {
		if err := c.app.Logout(c.r.Context(), c.session); err != nil {
			return nil, err
		}
	}
	c.endSession()
	return nil, nil
}

func changePassword(c *request) (any, error) {
	in, err := decode[struct{ Current, New string }](c)
	if err != nil {
		return nil, err
	}
	u, err := c.app.ChangePassword(c.r.Context(), c.actor, in.Current, in.New)
	if err != nil {
		return nil, err
	}
	return nil, c.startSession(u)
}

func deleteMe(c *request) (any, error) {
	in, err := decode[struct{ Password string }](c)
	if err != nil {
		return nil, err
	}
	if err := c.app.DeleteOwnAccount(c.r.Context(), c.actor, in.Password); err != nil {
		return nil, err
	}
	c.endSession()
	return nil, nil
}

func listInvites(c *request) (any, error) {
	invites, err := c.app.Invites(c.r.Context(), c.actor)
	return mapAll(invites, toInvite), err
}

func createInvite(c *request) (any, error) {
	token, err := c.app.CreateInvite(c.r.Context(), c.actor)
	return map[string]string{"token": token}, err
}

func deleteInvite(c *request) (any, error) {
	return nil, c.app.DeleteInvite(c.r.Context(), c.actor, c.pathID())
}

func getAdmin(c *request) (any, error) {
	o, err := c.app.AdminOverview(c.r.Context(), c.actor)
	return map[string]any{
		"registration": o.Registration,
		"invite_days":  o.Rules.Days,
		"invite_uses":  o.Rules.Uses,
		"users":        mapAll(o.Users, toMember),
	}, err
}

func setRegistration(c *request) (any, error) {
	in, err := decode[struct{ Mode domain.RegistrationMode }](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.SetRegistrationMode(c.r.Context(), c.actor, in.Mode)
}

func setInviteRules(c *request) (any, error) {
	in, err := decode[domain.InviteRules](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.SetInviteRules(c.r.Context(), c.actor, in)
}

func createReset(c *request) (any, error) {
	token, err := c.app.CreateReset(c.r.Context(), c.actor, c.pathID())
	return map[string]string{"token": token}, err
}

func setRole(c *request) (any, error) {
	in, err := decode[struct{ Role domain.Role }](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.SetRole(c.r.Context(), c.actor, c.pathID(), in.Role)
}

func setBlocked(c *request) (any, error) {
	in, err := decode[struct{ Blocked bool }](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.SetBlocked(c.r.Context(), c.actor, c.pathID(), in.Blocked)
}

func deleteUser(c *request) (any, error) {
	return nil, c.app.DeleteUser(c.r.Context(), c.actor, c.pathID())
}
