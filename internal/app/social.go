package app

import (
	"context"
	"errors"
	"slices"

	"checkmate/internal/domain"
)

// AddFriend asks someone by their exact username. If they asked first, both are friends at once.
func (a *App) AddFriend(ctx context.Context, actor Actor, username string) error {
	var me, other domain.User
	accepted := false
	err := a.run(ctx, func(tx Tx) (err error) {
		if me, err = tx.User(actor.UserID); err != nil {
			return err
		}
		other, err = tx.UserByName(username)
		if errors.Is(err, domain.ErrNotFound) || err == nil && other.ID == me.ID {
			return domain.ErrUnknownUser
		} else if err != nil {
			return err
		}
		state, err := tx.Friendship(me.ID, other.ID)
		switch {
		case errors.Is(err, domain.ErrNotFound):
			return tx.AddFriendRequest(me.ID, other.ID, a.now())
		case err != nil:
			return err
		case state == domain.FriendAccepted:
			return domain.ErrAlreadyFriends
		case state == domain.FriendOutgoing:
			return domain.ErrAlreadyRequested
		}
		accepted = true
		return tx.AcceptFriend(other.ID, me.ID)
	})
	if err != nil {
		return err
	}
	a.lobbyChanged(me.ID, other.ID)
	if !accepted {
		a.notify(other.ID, Message{Kind: domain.NoteFriend, Name: me.Username, Path: "/friends"})
	}
	return nil
}

func (a *App) AcceptFriend(ctx context.Context, actor Actor, userID int64) error {
	err := a.run(ctx, func(tx Tx) error {
		state, err := tx.Friendship(actor.UserID, userID)
		if err != nil {
			return err
		}
		if state != domain.FriendIncoming {
			return domain.ErrNotFound
		}
		return tx.AcceptFriend(userID, actor.UserID)
	})
	if err == nil {
		a.lobbyChanged(actor.UserID, userID)
	}
	return err
}

// RemoveFriend ends a friendship, declines a request or takes one back. Running games go on.
func (a *App) RemoveFriend(ctx context.Context, actor Actor, userID int64) error {
	err := a.run(ctx, func(tx Tx) error { return tx.DeleteFriend(actor.UserID, userID) })
	if err == nil {
		a.lobbyChanged(actor.UserID, userID)
	}
	return err
}

func areFriends(tx Tx, userID, otherID int64) (bool, error) {
	state, err := tx.Friendship(userID, otherID)
	if errors.Is(err, domain.ErrNotFound) {
		return false, nil
	}
	return state == domain.FriendAccepted, err
}

// Challenge proposes a game to a friend.
func (a *App) Challenge(ctx context.Context, actor Actor, userID int64, s domain.Settings) error {
	if err := s.Check(); err != nil {
		return err
	}
	name, err := query(ctx, a, func(tx Tx) (string, error) {
		friends, err := areFriends(tx, actor.UserID, userID)
		if err != nil {
			return "", err
		}
		if !friends {
			return "", domain.ErrNotFriends
		}
		if err := freeForTimedGame(tx, s.Control, actor.UserID); err != nil {
			return "", err
		}
		if err := tx.DeleteExpiredChallenges(a.now()); err != nil {
			return "", err
		}
		open, err := tx.ChallengesOf(actor.UserID, a.now())
		if err != nil {
			return "", err
		}
		open = slices.DeleteFunc(open, func(c domain.Challenge) bool { return c.FromID != actor.UserID })
		if len(open) >= domain.MaxChallenges {
			return "", domain.ErrTooManyChallenges
		}
		me, err := tx.User(actor.UserID)
		if err != nil {
			return "", err
		}
		_, err = tx.AddChallenge(domain.Challenge{
			FromID: actor.UserID, ToID: userID, Settings: s, ExpiresAt: a.now().Add(domain.ChallengeTime(s.Control)).Unix(),
		})
		return me.Username, err
	})
	if err != nil {
		return err
	}
	a.lobbyChanged(actor.UserID, userID)
	a.notify(userID, Message{Kind: domain.NoteChallenge, Name: name, Path: "/"})
	return nil
}

// freeForTimedGame fails if a game has a time limit and someone already plays another one with a limit.
func freeForTimedGame(tx Tx, c domain.Control, userIDs ...int64) error {
	if !c.Timed() {
		return nil
	}
	for _, id := range userIDs {
		busy, err := tx.HasTimedGame(id)
		if err != nil {
			return err
		}
		if busy {
			return domain.ErrTimedGameRunning
		}
	}
	return nil
}

// AcceptChallenge starts the game and returns its ID.
func (a *App) AcceptChallenge(ctx context.Context, actor Actor, id int64) (int64, error) {
	g, err := query(ctx, a, func(tx Tx) (domain.Game, error) {
		c, err := tx.Challenge(id, a.now())
		if err == nil && c.ToID != actor.UserID {
			err = domain.ErrNotFound
		}
		if err != nil {
			return domain.Game{}, err
		}
		return a.acceptChallenge(tx, c)
	})
	if err != nil {
		return 0, err
	}
	a.challengeAccepted(g, actor)
	return g.ID, nil
}

func (a *App) acceptChallenge(tx Tx, c domain.Challenge) (domain.Game, error) {
	if err := freeForTimedGame(tx, c.Control, c.FromID, c.ToID); err != nil {
		return domain.Game{}, err
	}
	if err := tx.DeleteChallenge(c.ID); err != nil {
		return domain.Game{}, err
	}
	return a.addGame(tx, domain.NewGame(c.FromID, c.ToID, c.Settings, coin(), a.now()))
}

func (a *App) challengeAccepted(g domain.Game, by Actor) {
	from := g.Player(g.ColorOf(by.UserID).Other())
	a.gameChanged(g)
	a.hub.send(from, Event{Kind: "started", Game: g.ID})
	a.notifyOpponent(g, by.UserID, domain.NoteAccepted)
}

// DeleteChallenge declines a challenge or takes it back.
func (a *App) DeleteChallenge(ctx context.Context, actor Actor, id int64) error {
	c, err := query(ctx, a, func(tx Tx) (domain.Challenge, error) {
		c, err := tx.Challenge(id, a.now())
		if err == nil && c.ToID != actor.UserID && c.FromID != actor.UserID {
			err = domain.ErrNotFound
		}
		if err != nil {
			return c, err
		}
		return c, tx.DeleteChallenge(id)
	})
	if err == nil {
		a.lobbyChanged(c.FromID, c.ToID)
	}
	return err
}

// Rematch proposes the same game with swapped colors. If the opponent already did, it starts and its ID
// is returned. Against the engine it always starts.
func (a *App) Rematch(ctx context.Context, actor Actor, gameID int64) (int64, error) {
	var settings domain.Settings
	var opponent int64
	var engineElo int
	var trainer bool
	var start string
	g, err := query(ctx, a, func(tx Tx) (started domain.Game, err error) {
		g, err := tx.Game(gameID)
		if err != nil {
			return started, err
		}
		color := g.ColorOf(actor.UserID)
		if color == "" {
			return started, domain.ErrNotFound
		}
		if g.Running() {
			return started, domain.ErrGameRunning
		}
		settings = domain.Settings{Color: color.Other(), Control: g.Control, Rated: g.Rated}
		opponent, engineElo, trainer, start = g.Player(color.Other()), g.EngineElo, g.Trainer, g.Start
		if engineElo > 0 {
			return started, nil
		}
		open, err := tx.ChallengesOf(actor.UserID, a.now())
		if err != nil {
			return started, err
		}
		for _, c := range open {
			if c.FromID == opponent && c.Settings == (domain.Settings{Color: color, Control: g.Control, Rated: g.Rated}) {
				return a.acceptChallenge(tx, c)
			}
		}
		return started, nil
	})
	switch {
	case err != nil:
		return 0, err
	case g.ID != 0:
		a.challengeAccepted(g, actor)
		return g.ID, nil
	case engineElo > 0:
		return a.PlayEngine(ctx, actor, engineElo, trainer, start, settings)
	}
	return 0, a.Challenge(ctx, actor, opponent, settings)
}

// Lobby is what a user has to deal with.
type Lobby struct {
	Games      []GameView
	Challenges []domain.Challenge
	Friends    []domain.Friend
}

func (a *App) Lobby(ctx context.Context, actor Actor) (Lobby, error) {
	return view(ctx, a, func(tx Tx) (l Lobby, err error) {
		games, err := tx.RunningGames(actor.UserID)
		if err != nil {
			return
		}
		if l.Games, err = a.gameViews(tx, games); err != nil {
			return
		}
		if l.Challenges, err = tx.ChallengesOf(actor.UserID, a.now()); err != nil {
			return
		}
		l.Friends, err = tx.Friends(actor.UserID)
		return
	})
}

// Profile is what friends see of each other.
type Profile struct {
	User    domain.User
	Record  domain.Record
	Ratings []domain.RatingPoint
}

func (a *App) Profile(ctx context.Context, actor Actor, userID int64) (Profile, error) {
	return view(ctx, a, func(tx Tx) (p Profile, err error) {
		if err = mayViewGamesOf(tx, actor, userID); err != nil {
			return
		}
		if p.User, err = tx.User(userID); err != nil {
			return
		}
		if p.Record, err = tx.Record(userID); err != nil {
			return
		}
		p.Ratings, err = tx.RatingHistory(userID)
		return
	})
}

func mayViewGamesOf(tx Tx, actor Actor, userID int64) error {
	if userID == actor.UserID {
		return nil
	}
	friends, err := areFriends(tx, actor.UserID, userID)
	if err == nil && !friends {
		err = domain.ErrNotFound
	}
	return err
}
