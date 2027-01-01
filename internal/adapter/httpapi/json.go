package httpapi

import (
	"checkmate/internal/app"
	"checkmate/internal/domain"
)

// The JSON format of the API; mirrored in web/src/lib/types.ts.

type userJSON struct {
	ID         int64       `json:"id"`
	Username   string      `json:"username"`
	Role       domain.Role `json:"role"`
	Rating     int         `json:"rating"`
	Muted      []string    `json:"muted"`
	Ntfy       string      `json:"ntfy"`       // where to subscribe, empty while it is off
	Onboarding string      `json:"onboarding"` // next step of the introduction, empty once it is done
}

// memberJSON is a user as admins see them.
type memberJSON struct {
	ID        int64       `json:"id"`
	Username  string      `json:"username"`
	Role      domain.Role `json:"role"`
	Blocked   bool        `json:"blocked"`
	InvitedBy string      `json:"invited_by"`
}

type inviteJSON struct {
	ID        int64  `json:"id"`
	Creator   string `json:"creator"`
	ExpiresAt int64  `json:"expires_at"`
	Uses      int    `json:"uses"`
}

type passkeyJSON struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	CreatedAt int64  `json:"created_at"`
}

type friendJSON struct {
	ID       int64              `json:"id"`
	Username string             `json:"username"`
	Rating   int                `json:"rating"`
	State    domain.FriendState `json:"state"`
}

type settingsJSON struct {
	Color     domain.Color `json:"color"` // empty for random
	Initial   int          `json:"initial"`
	Increment int          `json:"increment"`
	Rated     bool         `json:"rated"`
}

func (s settingsJSON) settings() domain.Settings {
	return domain.Settings{Color: s.Color, Control: domain.Control{Initial: s.Initial, Increment: s.Increment}, Rated: s.Rated}
}

type challengeJSON struct {
	ID       int64  `json:"id"`
	From     int64  `json:"from"`
	To       int64  `json:"to"`
	FromName string `json:"from_name"`
	ToName   string `json:"to_name"`
	settingsJSON
	ExpiresAt int64 `json:"expires_at"`
}

type playerJSON struct {
	ID      int64  `json:"id"` // 0 for Stockfish
	Name    string `json:"name"`
	Deleted bool   `json:"deleted"`
	Rating  int    `json:"rating"` // before the game
	Change  int    `json:"change"`
	MS      int64  `json:"ms"` // left on the clock right now
}

type gameJSON struct {
	ID        int64         `json:"id"`
	White     playerJSON    `json:"white"`
	Black     playerJSON    `json:"black"`
	Me        domain.Color  `json:"me"` // my side, empty if I only look at it
	EngineElo int           `json:"engine_elo"`
	Initial   int           `json:"initial"`
	Increment int           `json:"increment"`
	Rated     bool          `json:"rated"`
	Trainer   bool          `json:"trainer"` // the analysis is there during the game
	Start     string        `json:"start"`   // first position as FEN, empty for the usual one
	Moves     []string      `json:"moves"`
	Offer     domain.Color  `json:"offer"`
	Result    domain.Result `json:"result"`
	Reason    domain.Reason `json:"reason"`
	TurnAt    int64         `json:"turn_at"`  // Unix time
	ClaimAt   int64         `json:"claim_at"` // when I can claim the win, or 0
	EndedAt   int64         `json:"ended_at"`
	Messages  []messageJSON `json:"messages"`
}

type messageJSON struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user"`
	Ply       int    `json:"ply"`
	Text      string `json:"text"`
	CreatedAt int64  `json:"created_at"`
}

type evaluationJSON struct {
	CP   int    `json:"cp"`
	Mate int    `json:"mate"`
	Best string `json:"best"`
}

func mapAll[In, Out any](in []In, convert func(In) Out) []Out {
	out := make([]Out, len(in))
	for i, v := range in {
		out[i] = convert(v)
	}
	return out
}

func same[T any](v T) T { return v }

func (c *request) toUser(u domain.User) userJSON {
	return userJSON{u.ID, u.Username, u.Role, u.Rating, mapAll(u.Muted, same), c.app.NtfyURL(u), u.Onboarding}
}

func toMember(u domain.User) memberJSON {
	return memberJSON{u.ID, u.Username, u.Role, u.Blocked, u.InvitedBy}
}

func toInvite(i domain.Invite) inviteJSON {
	return inviteJSON{i.ID, i.Creator, i.ExpiresAt, i.Uses}
}

func toPasskey(p domain.Passkey) passkeyJSON { return passkeyJSON{p.ID, p.Name, p.CreatedAt} }

func toChallenge(c domain.Challenge) challengeJSON {
	return challengeJSON{
		c.ID, c.FromID, c.ToID, c.FromName, c.ToName,
		settingsJSON{c.Color, c.Control.Initial, c.Control.Increment, c.Rated},
		c.ExpiresAt,
	}
}

func (c *request) toGame(g app.GameView) gameJSON {
	white, black := g.Clocks(g.Now)
	me := g.ColorOf(c.actor.UserID)
	out := gameJSON{
		ID:        g.ID,
		White:     playerJSON{g.WhitePlayer.ID, g.WhitePlayer.Name, g.WhitePlayer.Deleted, g.WhiteRating, g.WhiteChange, white},
		Black:     playerJSON{g.BlackPlayer.ID, g.BlackPlayer.Name, g.BlackPlayer.Deleted, g.BlackRating, g.BlackChange, black},
		Me:        me,
		EngineElo: g.EngineElo, Initial: g.Control.Initial, Increment: g.Control.Increment, Rated: g.Rated, Trainer: g.Trainer,
		Start: g.Start, Moves: mapAll(g.Moves, same), Offer: g.Offer, Result: g.Result, Reason: g.Reason,
		TurnAt: g.TurnAt / 1000, EndedAt: g.EndedAt,
		Messages: mapAll(g.Messages, func(m domain.Message) messageJSON { return messageJSON(m) }),
	}
	if at, ok := g.ClaimAt(me); ok && me != "" {
		out.ClaimAt = at.Unix()
	}
	return out
}
