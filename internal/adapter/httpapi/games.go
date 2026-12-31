package httpapi

import (
	"context"
	"strconv"

	"checkmate/internal/app"
	"checkmate/internal/domain"
)

func getLobby(c *request) (any, error) {
	l, err := c.app.Lobby(c.r.Context(), c.actor)
	return map[string]any{
		"games":      mapAll(l.Games, c.toGame),
		"challenges": mapAll(l.Challenges, toChallenge),
		"friends":    mapAll(l.Friends, func(f domain.Friend) friendJSON { return friendJSON(f) }),
	}, err
}

func getProfile(c *request) (any, error) {
	p, err := c.app.Profile(c.r.Context(), c.actor, c.pathID())
	return map[string]any{
		"id": p.User.ID, "username": p.User.Username, "rating": p.User.Rating,
		"won": p.Record.Won, "drawn": p.Record.Drawn, "lost": p.Record.Lost,
		"ratings": mapAll(p.Ratings, func(r domain.RatingPoint) [2]int64 { return [2]int64{r.At, int64(r.Rating)} }),
	}, err
}

func addFriend(c *request) (any, error) {
	in, err := decode[struct{ Username string }](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.AddFriend(c.r.Context(), c.actor, in.Username)
}

func acceptFriend(c *request) (any, error) {
	return nil, c.app.AcceptFriend(c.r.Context(), c.actor, c.pathID())
}

func removeFriend(c *request) (any, error) {
	return nil, c.app.RemoveFriend(c.r.Context(), c.actor, c.pathID())
}

func createChallenge(c *request) (any, error) {
	in, err := decode[struct {
		User int64
		settingsJSON
	}](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.Challenge(c.r.Context(), c.actor, in.User, in.settings())
}

// started answers with the new game, or with 0 if it did not begin yet.
func started(id int64, err error) (any, error) { return map[string]int64{"game": id}, err }

func acceptChallenge(c *request) (any, error) {
	return started(c.app.AcceptChallenge(c.r.Context(), c.actor, c.pathID()))
}

func deleteChallenge(c *request) (any, error) {
	return nil, c.app.DeleteChallenge(c.r.Context(), c.actor, c.pathID())
}

func playEngine(c *request) (any, error) {
	in, err := decode[struct {
		Elo     int
		Trainer bool
		Start   string // FEN, empty for the usual position
		settingsJSON
	}](c)
	if err != nil {
		return nil, err
	}
	return started(c.app.PlayEngine(c.r.Context(), c.actor, in.Elo, in.Trainer, in.Start, in.settings()))
}

func importGame(c *request) (any, error) {
	in, err := decode[struct {
		Start string
		Moves []string
	}](c)
	if err != nil {
		return nil, err
	}
	return started(c.app.ImportGame(c.r.Context(), c.actor, in.Start, in.Moves))
}

func rematch(c *request) (any, error) {
	return started(c.app.Rematch(c.r.Context(), c.actor, c.pathID()))
}

func listGames(c *request) (any, error) {
	query := c.r.URL.Query()
	user, _ := strconv.ParseInt(query.Get("user"), 10, 64) // 0 never exists
	offset, _ := strconv.Atoi(query.Get("offset"))         // 0 for the first page
	games, more, err := c.app.FinishedGames(c.r.Context(), c.actor, user, offset)
	return map[string]any{"games": mapAll(games, c.toGame), "more": more}, err
}

func getGame(c *request) (any, error) {
	g, err := c.app.Game(c.r.Context(), c.actor, c.pathID())
	if err != nil {
		return nil, err
	}
	return c.toGame(g), nil
}

func move(c *request) (any, error) {
	in, err := decode[struct {
		Move string
		Ply  int
	}](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.Move(c.r.Context(), c.actor, c.pathID(), in.Move, in.Ply)
}

// gameAction handles everything a player can do that needs no more than the game.
func gameAction(act func(*app.App, context.Context, app.Actor, int64) error) handler {
	return func(c *request) (any, error) { return nil, act(c.app, c.r.Context(), c.actor, c.pathID()) }
}

func say(c *request) (any, error) {
	in, err := decode[struct {
		Text string
		Ply  int
	}](c)
	if err != nil {
		return nil, err
	}
	return nil, c.app.Say(c.r.Context(), c.actor, c.pathID(), in.Ply, in.Text)
}

func getAnalysis(c *request) (any, error) {
	v, err := c.app.Analysis(c.r.Context(), c.actor, c.pathID())
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"total": v.Total,
		"evaluations": mapAll(v.Evaluations, func(e domain.Evaluation) evaluationJSON {
			return evaluationJSON{e.CP, e.Mate, e.Best}
		}),
		"marks": mapAll(v.Marks, same),
		"white": v.WhiteAccuracy,
		"black": v.BlackAccuracy,
	}, nil
}

func getLine(c *request) (any, error) {
	ply, err := strconv.Atoi(c.r.URL.Query().Get("ply"))
	if err != nil {
		return nil, domain.ErrInvalid
	}
	moves, err := c.app.Line(c.r.Context(), c.actor, c.pathID(), ply)
	return map[string]any{"moves": moves}, err
}

func getHint(c *request) (any, error) {
	level, _ := strconv.Atoi(c.r.URL.Query().Get("level")) // the least if it is missing
	v, err := c.app.Hint(c.r.Context(), c.actor, c.pathID(), level)
	return map[string]any{"about": v.About, "from": v.From, "move": v.Move}, err
}

func getPGN(c *request) (any, error) {
	pgn, err := c.app.PGN(c.r.Context(), c.actor, c.pathID())
	return map[string]string{"pgn": pgn}, err
}
