package app

import (
	"context"
	"errors"
	"log/slog"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"checkmate/internal/domain"
)

const (
	moveTime     = 500 * time.Millisecond
	analysisTime = 500 * time.Millisecond // per position
	maxPause     = 15 * time.Second       // more would be boring
	usualLead    = 1.9                    // of the best move in percent, makes an effort of 1
)

// engineMove lets Stockfish answer. It tries again until there is a move or the game has gone on without one.
func (a *App) engineMove(g domain.Game) {
	for wait := time.Second; ; wait = min(2*wait, time.Minute) {
		err := a.tryEngineMove(g)
		if err == nil || errors.Is(err, domain.ErrGameOver) || errors.Is(err, errNoChange) || a.life.Err() != nil {
			return
		}
		slog.Error("Stockfish did not move", "game", g.ID, "error", err)
		select {
		case <-time.After(wait):
		case <-a.life.Done():
			return
		}
	}
}

func (a *App) tryEngineMove(g domain.Game) error {
	if a.opponent == nil { // was there when the game began
		return domain.ErrNoEngine
	}
	color := g.Turn()
	start, think := time.Now(), moveTime
	var left int64 // on the clock
	if g.Control.Timed() {
		white, black := g.Clocks(a.now())
		left = white
		if color == domain.Black {
			left = black
		}
		think = max(min(think, time.Duration(left)*time.Millisecond/20), 10*time.Millisecond)
	}
	moves, err := g.LegalMoves()
	if err != nil {
		return err
	}
	var move string
	lead := usualLead
	if rand.Float64() < slipChance(g.EngineElo) {
		move = moves[rand.IntN(len(moves))] // a running game has at least one
	} else {
		best, err := a.opponent.Search(a.life, g.Start, g.Moves, max(g.EngineElo, domain.MinRatedElo), think)
		if err != nil {
			return err
		}
		move, lead = best.Best, best.Lead
	}
	select {
	case <-time.After(time.Until(start.Add(a.pause(g, left, effort(g, move, len(moves), lead))))):
	case <-a.life.Done():
		return a.life.Err()
	}
	_, err = a.changeGame(a.life, g.ID, func(now *domain.Game) error {
		if !slices.Equal(now.Moves, g.Moves) { // also after taking back
			return errNoChange
		}
		return now.Play(color, move, a.now())
	})
	return err
}

// pause is how long the engine takes at least to answer, because nobody plays at once. The trainer
// needs a little longer, so that one can see what the own move was worth.
func (a *App) pause(g domain.Game, left int64, effort float64) time.Duration {
	if a.hurry {
		return 0
	}
	pause := 800*time.Millisecond + rand.N(1200*time.Millisecond)
	if g.Control.Timed() {
		pause = clockPause(g, left, effort*math.Exp(0.35*rand.NormFloat64())) // mostly near 1, at times much longer
	}
	if g.Trainer {
		pause += 700 * time.Millisecond
	}
	if g.Control.Timed() {
		pause = min(pause, maxPause, time.Duration(left)*time.Millisecond/10)
	}
	return pause
}

// clockPause shares out the time on the clock like a person would. Lichess does it in a similar way.
func clockPause(g domain.Game, left int64, effort float64) time.Duration {
	usual := float64(left)/80 + float64(g.Control.Increment)*1000/2
	return time.Duration(usual * effort * float64(time.Millisecond))
}

// effort is how long a move takes compared to a usual one. Strong players save time on easy moves for the
// hard ones, weak players spend it more evenly.
// shortcut: the factors are guessed, not measured. Tune them if the engine feels too fast or too slow.
func effort(g domain.Game, move string, choices int, lead float64) float64 {
	e := 0.6 + 1.4*math.Exp(-lead/1.5) // 2 if the second best move is as good, 0.6 if it is much worse
	switch played := len(g.Moves); {
	case choices == 1:
		e = 0.3
	case g.Start == "" && played < 10, played > 0 && move[2:4] == g.Moves[played-1][2:4]: // the opening, or taking the piece that just moved
		e = 0.4
	}
	return math.Pow(e, min(0.3+0.7*float64(g.EngineElo-domain.MinEngineElo)/1600, 1))
}

// slipChance is how often the engine plays any legal move, to be weaker than Stockfish can be by itself.
// shortcut: guessed, not measured. Measure it against rated players once there are enough games.
func slipChance(elo int) float64 {
	return 0.5 * float64(max(domain.MinRatedElo-elo, 0)) / (domain.MinRatedElo - domain.MinEngineElo)
}

func (a *App) wakeAnalysis() {
	select {
	case a.analyse <- struct{}{}:
	default: // is awake already
	}
}

// watchAnalysis evaluates all positions one after the other, also those of running games. So little is
// left to do when a game ends. Only the trainer shows it before, see Analysis.
func (a *App) watchAnalysis() {
	const pause = time.Minute
	var failed []int64 // games that must not hold up the others
	var retry time.Time
	for {
		if time.Now().After(retry) {
			failed = nil
		}
		id, err := a.analyseNext(a.life, failed)
		var wait <-chan time.Time
		wake := a.analyse
		switch {
		case a.life.Err() != nil:
			return
		case err == nil:
			continue
		case errors.Is(err, domain.ErrNotFound):
			if len(failed) > 0 {
				wait = time.After(time.Until(retry))
			}
		default:
			slog.Error("analysis failed", "game", id, "error", err)
			if id != 0 {
				if len(failed) == 0 {
					retry = time.Now().Add(pause)
				}
				failed = append(failed, id)
				continue
			}
			wait, wake = time.After(pause), nil
		}
		select {
		case <-wake:
		case <-wait:
		case <-a.life.Done():
			return
		}
	}
}

// analyseNext evaluates one position and returns its game, or 0 if it did not get that far.
func (a *App) analyseNext(ctx context.Context, except []int64) (int64, error) {
	g, err := view(ctx, a, func(tx Tx) (domain.Game, error) { return tx.NextToAnalyse(except) })
	if err != nil {
		return 0, err
	}
	return g.ID, a.analysePosition(ctx, g)
}

// analysePosition evaluates the next position of a game.
func (a *App) analysePosition(ctx context.Context, g domain.Game) error {
	ply := g.Analysed
	e, err := a.analyst.Search(ctx, g.Start, g.Moves[:ply], 0, analysisTime)
	if err != nil {
		return err
	}
	if g.TurnAfter(ply) == domain.Black { // it was Black's view
		e.CP, e.Mate = -e.CP, -e.Mate
	}
	if e.Best == "" && ply == len(g.Moves) {
		mated, err := g.Mated()
		if err != nil {
			return err
		}
		if mated {
			e.Mate = 1
			if g.Turn() == domain.White {
				e.Mate = -1
			}
		}
	}
	return a.run(ctx, func(tx Tx) error {
		now, err := tx.Game(g.ID)
		if err != nil {
			return err
		}
		if now.Analysed != ply || len(now.Moves) < ply || !slices.Equal(now.Moves[:ply], g.Moves[:ply]) {
			return nil // the move was taken back in the meantime
		}
		return tx.AddEvaluation(g.ID, ply, e)
	})
}

// AnalysisView is what the engine says about a game. It can still be incomplete.
type AnalysisView struct {
	domain.Analysis
	Evaluations []domain.Evaluation // from the starting position on
	Total       int
}

// Analysis fails for running games, where it would help to cheat. The trainer judges the moves of a running
// game, but does not tell what to play next.
func (a *App) Analysis(ctx context.Context, actor Actor, id int64) (AnalysisView, error) {
	if a.analyst == nil {
		return AnalysisView{}, domain.ErrNoEngine
	}
	return view(ctx, a, func(tx Tx) (v AnalysisView, err error) {
		g, err := visibleGame(tx, actor, id)
		if err != nil {
			return
		}
		if g.Running() && !g.Trainer {
			return v, domain.ErrGameRunning
		}
		v.Total = len(g.Moves) + 1
		if v.Evaluations, err = tx.Evaluations(id); err == nil {
			v.Analysis, err = domain.Analyse(g.Start, g.Moves, v.Evaluations)
			if g.Running() && len(v.Evaluations) == v.Total {
				v.Evaluations[len(g.Moves)].Best = ""
			}
		}
		return
	})
}

// lineLength is how many moves show why a move is best. It is odd, so the side that plays it also has the last word.
const lineLength = 7

// Line returns the best move after the first moves of a finished game and what would follow. It is searched on
// demand, because only few positions need it.
func (a *App) Line(ctx context.Context, actor Actor, id int64, ply int) ([]string, error) {
	if a.analyst == nil {
		return nil, domain.ErrNoEngine
	}
	var moves []string
	var start, best string
	err := a.store.InReadTx(ctx, func(tx Tx) error {
		g, err := visibleGame(tx, actor, id)
		if err != nil {
			return err
		}
		if g.Running() {
			return domain.ErrGameRunning
		}
		evaluations, err := tx.Evaluations(id)
		if err != nil {
			return err
		}
		if ply < 0 || ply >= len(evaluations) || evaluations[ply].Best == "" {
			return domain.ErrNotFound
		}
		start, moves, best = g.Start, g.Moves[:ply:ply], evaluations[ply].Best
		return nil
	})
	if err != nil {
		return nil, err
	}
	e, err := a.analyst.Search(ctx, start, append(moves, best), 0, analysisTime) // after the best move, so that the line begins with it
	if err != nil {
		return nil, err
	}
	line := append([]string{best}, strings.Fields(e.Line)...)
	return line[:min(len(line), lineLength)], nil
}

// HintView tells more with each level: what to look for, the piece to move, the move.
type HintView struct {
	About domain.Hint
	From  string // square, from level 2 on
	Move  string // from level 3 on
}

// Hint helps with the next move. Only the trainer does that.
func (a *App) Hint(ctx context.Context, actor Actor, id int64, level int) (HintView, error) {
	return view(ctx, a, func(tx Tx) (v HintView, err error) {
		g, err := tx.Game(id)
		if err != nil {
			return
		}
		switch color := g.ColorOf(actor.UserID); {
		case color == "":
			return v, domain.ErrNotFound
		case !g.Running():
			return v, domain.ErrGameOver
		case !g.Trainer:
			return v, domain.ErrNoHint
		case color != g.Turn():
			return v, domain.ErrNotYourTurn
		}
		evaluations, err := tx.Evaluations(id)
		if err != nil {
			return
		}
		if len(evaluations) <= len(g.Moves) {
			return v, domain.ErrNoHint // still thinking
		}
		e := evaluations[len(g.Moves)]
		if v.About, err = domain.HintFor(g.Start, g.Moves, e); err != nil {
			return
		}
		if level >= 2 {
			v.From = e.Best[:2]
		}
		if level >= 3 {
			v.Move = e.Best
		}
		return
	})
}
