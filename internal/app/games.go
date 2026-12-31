package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"

	"checkmate/internal/domain"
)

const gamesPerPage = 20

// Player is one side of a game as others see it.
type Player struct {
	ID      int64  // 0 for the engine
	Name    string // empty for the engine and deleted users
	Deleted bool
}

// GameView is a game with what surrounds it.
type GameView struct {
	domain.Game
	WhitePlayer Player
	BlackPlayer Player
	Now         time.Time // to which the clocks refer
	Messages    []domain.Message
}

func coin() bool { return rand.IntN(2) == 0 }

func (a *App) gameView(tx Tx, g domain.Game) (GameView, error) {
	views, err := a.gameViews(tx, []domain.Game{g})
	if err != nil {
		return GameView{}, err
	}
	return views[0], nil
}

func (a *App) gameViews(tx Tx, games []domain.Game) ([]GameView, error) {
	known := map[int64]Player{0: {}}
	player := func(id int64) (Player, error) {
		p, ok := known[id]
		if !ok {
			u, err := tx.User(id)
			if err != nil {
				return p, err
			}
			p = Player{ID: id, Name: u.Username, Deleted: u.Deleted}
			if u.Deleted {
				p.Name = ""
			}
			known[id] = p
		}
		return p, nil
	}
	views := make([]GameView, len(games))
	for i, g := range games {
		if g.Reason == domain.ByImport { // whoever imported it did not play
			views[i] = GameView{Game: g, Now: a.now()}
			continue
		}
		white, err := player(g.White)
		if err != nil {
			return nil, err
		}
		black, err := player(g.Black)
		if err != nil {
			return nil, err
		}
		views[i] = GameView{Game: g, WhitePlayer: white, BlackPlayer: black, Now: a.now()}
	}
	return views, nil
}

// addGame notes the ratings of both sides and stores a new game.
func (a *App) addGame(tx Tx, g domain.Game) (domain.Game, error) {
	var err error
	if g.WhiteRating, _, err = strength(tx, g, domain.White); err != nil {
		return g, err
	}
	if g.BlackRating, _, err = strength(tx, g, domain.Black); err != nil {
		return g, err
	}
	g.ID, err = tx.AddGame(g)
	return g, err
}

// strength returns the current rating of a side and how many rated games stand behind it.
func strength(tx Tx, g domain.Game, c domain.Color) (rating, games int, err error) {
	id := g.Player(c)
	if id == 0 {
		return g.EngineElo, 0, nil
	}
	u, err := tx.User(id)
	return u.Rating, u.RatedGames, err
}

// PlayEngine starts a game against Stockfish and returns its ID. With the trainer, the analysis is there
// during the game, so it cannot be rated. Neither can a game from a position in FEN, which is empty for the usual one.
func (a *App) PlayEngine(ctx context.Context, actor Actor, elo int, trainer bool, start string, s domain.Settings) (int64, error) {
	if a.opponent == nil {
		return 0, domain.ErrNoEngine
	}
	if err := s.Check(); err != nil {
		return 0, err
	}
	if elo < domain.MinEngineElo || elo > domain.MaxEngineElo || s.Rated && (trainer || start != "" || elo < domain.MinRatedElo) {
		return 0, domain.ErrInvalid
	}
	g, err := query(ctx, a, func(tx Tx) (domain.Game, error) {
		if err := freeForTimedGame(tx, s.Control, actor.UserID); err != nil {
			return domain.Game{}, err
		}
		g := domain.NewGame(actor.UserID, 0, s, coin(), a.now())
		g.EngineElo, g.Trainer = elo, trainer
		if err := g.StartFrom(start); err != nil {
			return g, err
		}
		return a.addGame(tx, g)
	})
	if err != nil {
		return 0, err
	}
	a.gameChanged(g)
	return g.ID, nil
}

// ImportGame stores a game from elsewhere and has it analysed. It returns its ID.
func (a *App) ImportGame(ctx context.Context, actor Actor, start string, moves []string) (int64, error) {
	if a.analyst == nil {
		return 0, domain.ErrNoEngine
	}
	g, err := domain.ImportGame(actor.UserID, start, moves, a.now())
	if err != nil {
		return 0, err
	}
	id, err := query(ctx, a, func(tx Tx) (int64, error) {
		waiting, err := tx.WaitingImports(actor.UserID)
		if err != nil {
			return 0, err
		}
		if waiting >= domain.MaxImports {
			return 0, domain.ErrTooManyImports
		}
		if g.ID, err = tx.AddGame(g); err != nil {
			return 0, err
		}
		return g.ID, tx.UpdateGame(g) // a new game has no moves yet
	})
	if err != nil {
		return 0, err
	}
	a.wakeAnalysis()
	return id, nil
}

// Game returns a game to its players, and to their friends once it is over. Only players get the chat.
func (a *App) Game(ctx context.Context, actor Actor, id int64) (GameView, error) {
	v, err := view(ctx, a, func(tx Tx) (GameView, error) {
		g, err := visibleGame(tx, actor, id)
		if err != nil {
			return GameView{}, err
		}
		v, err := a.gameView(tx, g)
		if err == nil && g.ColorOf(actor.UserID) != "" {
			v.Messages, err = tx.Messages(id)
		}
		return v, err
	})
	return v, err
}

func visibleGame(tx Tx, actor Actor, id int64) (domain.Game, error) {
	g, err := tx.Game(id)
	if err != nil || g.ColorOf(actor.UserID) != "" {
		return g, err
	}
	if !g.Running() {
		for _, player := range []int64{g.White, g.Black} {
			if player == actor.UserID { // who imported it
				return g, nil
			}
			friends, err := areFriends(tx, actor.UserID, player)
			if err != nil || friends {
				return g, err
			}
		}
	}
	return domain.Game{}, domain.ErrNotFound
}

// FinishedGames returns a page of the games of the actor or of a friend, and whether there are more.
func (a *App) FinishedGames(ctx context.Context, actor Actor, userID int64, offset int) (games []GameView, more bool, err error) {
	games, err = view(ctx, a, func(tx Tx) ([]GameView, error) {
		if err := mayViewGamesOf(tx, actor, userID); err != nil {
			return nil, err
		}
		games, err := tx.FinishedGames(userID, gamesPerPage+1, max(offset, 0))
		if err != nil {
			return nil, err
		}
		more = len(games) > gamesPerPage
		return a.gameViews(tx, games[:min(len(games), gamesPerPage)])
	})
	return
}

func (a *App) PGN(ctx context.Context, actor Actor, id int64) (string, error) {
	return view(ctx, a, func(tx Tx) (string, error) {
		g, err := visibleGame(tx, actor, id)
		if err != nil {
			return "", err
		}
		v, err := a.gameView(tx, g)
		if err != nil {
			return "", err
		}
		name := func(p Player) string {
			switch {
			case g.Reason == domain.ByImport:
				return "?"
			case p.ID == 0:
				return "Stockfish"
			case p.Deleted:
				return "?"
			}
			return p.Name
		}
		return g.PGN(name(v.WhitePlayer), name(v.BlackPlayer))
	})
}

// errNoChange ends a transaction in which there was nothing to do.
var errNoChange = errors.New("nothing to change")

// changeGame applies work to a running game, unless its time is up. Then that ends the game and
// the caller gets ErrGameOver.
func (a *App) changeGame(ctx context.Context, id int64, work func(*domain.Game) error) (domain.Game, error) {
	expired := false
	g, err := query(ctx, a, func(tx Tx) (domain.Game, error) {
		g, err := tx.Game(id)
		if err != nil {
			return g, err
		}
		if !g.Running() {
			return g, domain.ErrGameOver
		}
		moves := len(g.Moves)
		if expired = g.Expire(a.now()); !expired {
			if err := work(&g); err != nil {
				return g, err
			}
		}
		if len(g.Moves) < moves {
			if err := tx.DropEvaluations(id, len(g.Moves)+1); err != nil {
				return g, err
			}
		}
		return g, saveGame(tx, &g)
	})
	if err != nil {
		return g, err
	}
	a.gameChanged(g)
	if expired {
		a.notifyEnd(g, 0)
		return g, domain.ErrGameOver
	}
	return g, nil
}

// saveGame also settles the ratings when a rated game has ended.
func saveGame(tx Tx, g *domain.Game) error {
	if g.Rated && !g.Running() && g.Result != domain.Aborted {
		white, whiteGames, err := strength(tx, *g, domain.White)
		if err != nil {
			return err
		}
		black, blackGames, err := strength(tx, *g, domain.Black)
		if err != nil {
			return err
		}
		// Other games may have ended since this one began.
		g.WhiteRating, g.BlackRating = white, black
		if g.White != 0 {
			g.WhiteChange = domain.EloChange(white, whiteGames, black, g.Result.Score(domain.White))
			if err := addRating(tx, g.White, g.WhiteChange); err != nil {
				return err
			}
		}
		if g.Black != 0 {
			g.BlackChange = domain.EloChange(black, blackGames, white, g.Result.Score(domain.Black))
			if err := addRating(tx, g.Black, g.BlackChange); err != nil {
				return err
			}
		}
	}
	return tx.UpdateGame(*g)
}

func addRating(tx Tx, userID int64, change int) error {
	u, err := tx.User(userID)
	if err != nil {
		return err
	}
	u.Rating += change
	u.RatedGames++
	return tx.UpdateUser(u)
}

// asPlayer changes a game for one of its players.
func (a *App) asPlayer(ctx context.Context, actor Actor, id int64, work func(*domain.Game, domain.Color) error) (domain.Game, error) {
	return a.changeGame(ctx, id, func(g *domain.Game) error {
		color := g.ColorOf(actor.UserID)
		if color == "" {
			return domain.ErrNotFound
		}
		return work(g, color)
	})
}

// Move plays a move. The number of moves before it keeps a repeated request from doing harm.
func (a *App) Move(ctx context.Context, actor Actor, id int64, move string, ply int) error {
	g, err := a.asPlayer(ctx, actor, id, func(g *domain.Game, c domain.Color) error {
		if ply != len(g.Moves) {
			return domain.ErrNotYourTurn
		}
		return g.Play(c, move, a.now())
	})
	if err != nil {
		return err
	}
	if g.Running() {
		a.notifyOpponent(g, actor.UserID, domain.NoteTurn)
	} else {
		a.notifyEnd(g, actor.UserID)
	}
	return nil
}

func (a *App) TakeBack(ctx context.Context, actor Actor, id int64) error {
	_, err := a.asPlayer(ctx, actor, id, func(g *domain.Game, c domain.Color) error { return g.TakeBack(c, a.now()) })
	return err
}

func (a *App) Resign(ctx context.Context, actor Actor, id int64) error {
	return a.finish(ctx, actor, id, func(g *domain.Game, c domain.Color) error { return g.Resign(c, a.now()) })
}

func (a *App) Abort(ctx context.Context, actor Actor, id int64) error {
	return a.finish(ctx, actor, id, func(g *domain.Game, _ domain.Color) error { return g.Abort(a.now()) })
}

// Claim takes the win when the opponent has not moved for two weeks.
func (a *App) Claim(ctx context.Context, actor Actor, id int64) error {
	return a.finish(ctx, actor, id, func(g *domain.Game, c domain.Color) error { return g.Claim(c, a.now()) })
}

func (a *App) finish(ctx context.Context, actor Actor, id int64, work func(*domain.Game, domain.Color) error) error {
	g, err := a.asPlayer(ctx, actor, id, work)
	if err == nil {
		a.notifyEnd(g, actor.UserID)
	}
	return err
}

// OfferDraw offers a draw, or accepts the one of the opponent.
func (a *App) OfferDraw(ctx context.Context, actor Actor, id int64) error {
	g, err := a.asPlayer(ctx, actor, id, func(g *domain.Game, c domain.Color) error { return g.OfferDraw(c, a.now()) })
	if err != nil {
		return err
	}
	if g.Running() {
		a.notifyOpponent(g, actor.UserID, domain.NoteDraw)
	} else {
		a.notifyEnd(g, actor.UserID)
	}
	return nil
}

func (a *App) DeclineDraw(ctx context.Context, actor Actor, id int64) error {
	_, err := a.asPlayer(ctx, actor, id, func(g *domain.Game, c domain.Color) error { return g.DeclineDraw(c) })
	return err
}

// Say adds a message to the chat of a game, which stays open after the end.
func (a *App) Say(ctx context.Context, actor Actor, id int64, ply int, text string) error {
	g, err := query(ctx, a, func(tx Tx) (domain.Game, error) {
		g, err := tx.Game(id)
		if err != nil {
			return g, err
		}
		if g.ColorOf(actor.UserID) == "" || g.WithEngine() {
			return g, domain.ErrNotFound
		}
		m := domain.Message{UserID: actor.UserID, Ply: ply, Text: text, CreatedAt: a.now().Unix()}
		if err := g.CheckMessage(&m); err != nil {
			return g, err
		}
		all, err := tx.Messages(id)
		if err != nil {
			return g, err
		}
		if len(all) >= domain.MaxMessages {
			return g, domain.ErrTooManyMessages
		}
		return g, tx.AddMessage(id, m)
	})
	if err != nil {
		return err
	}
	a.hub.send(g.White, Event{Kind: "game", Game: g.ID})
	a.hub.send(g.Black, Event{Kind: "game", Game: g.ID})
	a.notifyOpponent(g, actor.UserID, domain.NoteChat)
	return nil
}

// gameChanged does everything that follows from the new state of a game. Call it after the transaction.
func (a *App) gameChanged(g domain.Game) {
	for _, id := range []int64{g.White, g.Black} {
		if id != 0 {
			a.hub.send(id, Event{Kind: "game", Game: g.ID})
			a.lobbyChanged(id)
		}
	}
	if deadline, ok := g.Deadline(); ok {
		a.timers.set(g.ID, deadline.Sub(a.now()), func() { a.background(func() { a.expire(g.ID) }) })
	} else {
		a.timers.remove(g.ID)
	}
	if g.EngineToMove() {
		a.background(func() { a.engineMove(g) })
	}
	a.wakeAnalysis()
}

// expire ends a game whose time is up, or sets the timer again if someone moved in the meantime.
func (a *App) expire(id int64) {
	g, err := a.changeGame(a.life, id, func(g *domain.Game) error {
		deadline, _ := g.Deadline()
		a.timers.set(id, deadline.Sub(a.now()), func() { a.background(func() { a.expire(id) }) })
		return errNoChange
	})
	if err != nil && !errors.Is(err, domain.ErrGameOver) && !errors.Is(err, errNoChange) && a.life.Err() == nil {
		slog.Error("cannot end a game on time", "game", g.ID, "error", err)
		a.timers.set(id, 5*time.Second, func() { a.background(func() { a.expire(id) }) })
	}
}

// resumeGames goes on after a restart. Whoever has to move gets the time back that the turn had taken,
// because nobody could play while the server was away.
func (a *App) resumeGames(ctx context.Context) error {
	games, err := query(ctx, a, func(tx Tx) ([]domain.Game, error) {
		games, err := tx.AllRunningGames()
		if err != nil {
			return nil, err
		}
		for i := range games {
			if games[i].Control.Timed() {
				games[i].TurnAt = a.now().UnixMilli()
				if err := tx.UpdateGame(games[i]); err != nil {
					return nil, err
				}
			}
		}
		return games, nil
	})
	for _, g := range games {
		a.gameChanged(g)
	}
	return err
}

func gamePath(g domain.Game) string { return fmt.Sprint("/games/", g.ID) }

// notifyOpponent tells the other player something, unless they have the game open anyway.
func (a *App) notifyOpponent(g domain.Game, from int64, kind string) {
	other := g.Player(g.ColorOf(from).Other())
	a.notifyPlayer(g, other, kind, "")
}

// notifyEnd tells everyone but the one who caused it.
func (a *App) notifyEnd(g domain.Game, by int64) {
	for _, c := range []domain.Color{domain.White, domain.Black} {
		if g.Player(c) == by {
			continue
		}
		result := "lost"
		switch {
		case g.Result == domain.Aborted:
			result = "aborted"
		case g.Result == domain.Drawn:
			result = "drawn"
		case g.Result.Score(c) == 1:
			result = "won"
		}
		a.notifyPlayer(g, g.Player(c), domain.NoteEnd, result)
	}
}

func (a *App) notifyPlayer(g domain.Game, userID int64, kind, result string) {
	// Stockfish answers within seconds, so hardly anybody has left by then.
	if g.WithEngine() || a.hub.watching(userID, g.ID) {
		return
	}
	other := g.Player(g.ColorOf(userID).Other())
	a.background(func() {
		u, err := view(a.life, a, func(tx Tx) (domain.User, error) { return tx.User(other) })
		if err != nil {
			slog.Error("cannot load the opponent", "error", err)
			return
		}
		name := u.Username
		if u.Deleted {
			name = "?"
		}
		a.notify(userID, Message{Kind: kind, Name: name, Result: result, Path: gamePath(g)})
	})
}

// timers end games on time. The zero value is ready to use.
type timers struct {
	mu     sync.Mutex
	timers map[int64]*time.Timer
}

func (t *timers) set(id int64, wait time.Duration, action func()) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.timers == nil {
		t.timers = map[int64]*time.Timer{}
	}
	if old := t.timers[id]; old != nil {
		old.Stop()
	}
	t.timers[id] = time.AfterFunc(max(wait, 0)+time.Millisecond, action) // not a moment before the deadline
}

func (t *timers) remove(id int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if old := t.timers[id]; old != nil {
		old.Stop()
		delete(t.timers, id)
	}
}

func (t *timers) clear() {
	t.mu.Lock()
	defer t.mu.Unlock()
	for id, timer := range t.timers {
		timer.Stop()
		delete(t.timers, id)
	}
}
