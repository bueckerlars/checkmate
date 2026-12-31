package domain

import (
	"math"

	"github.com/corentings/chess/v2"
)

// Evaluation is what the engine thinks of a position.
type Evaluation struct {
	CP   int     // hundredths of a pawn for White, if there is no mate
	Mate int     // moves until mate, negative if Black wins
	Best string  // move as in e2e4, empty if the game is over
	Lead float64 // chance to win in percent that the second best move would cost, 0 if there is none
	Line string  // best play from here on, moves separated by spaces; not stored
}

// Mark says how good a move was.
type Mark string

const (
	Brilliant  Mark = "brilliant" // the best move, and it gives up a piece
	Great      Mark = "great"     // the only good move
	Best       Mark = "best"
	Good       Mark = "good"
	Inaccuracy Mark = "inaccuracy"
	Mistake    Mark = "mistake"
	Blunder    Mark = "blunder"
)

// How much chance to win a move must cost, in percent.
const (
	inaccuracyLoss = 5
	mistakeLoss    = 10
	blunderLoss    = 15
)

// Analysis judges the evaluated part of a game.
type Analysis struct {
	Marks         []Mark // one per move
	WhiteAccuracy float64
	BlackAccuracy float64
}

// WinChance turns an evaluation into White's chance to win in percent, with the formula of Lichess.
func (e Evaluation) WinChance() float64 {
	switch {
	case e.Mate > 0:
		return 100
	case e.Mate < 0:
		return 0
	}
	return 50 + 50*(2/(1+math.Exp(-0.00368208*float64(e.CP)))-1)
}

// Analyse compares each position with the one before. The first evaluation belongs to the starting position,
// see Game.Start.
func Analyse(start string, moves []string, evaluations []Evaluation) (Analysis, error) {
	var a Analysis
	var sum, count [2]float64
	last := chess.NoSquare // where the last move captured
	position, err := startPosition(start)
	if err != nil {
		return a, err
	}
	for i := 1; i < len(evaluations); i++ {
		before, after := evaluations[i-1].WinChance(), evaluations[i].WinChance()
		side := 0
		if position.Turn() == chess.Black { // as the player sees it
			side, before, after = 1, 100-before, 100-after
		}
		loss := max(before-after, 0)

		move, err := findMove(position, moves[i-1])
		if err != nil {
			return a, err
		}
		next := position.Update(move)
		captured := value(position.Board().Piece(move.S2()))
		mark := Good
		switch {
		case moves[i-1] == evaluations[i-1].Best: // whatever a second look says
			second := before - evaluations[i-1].Lead
			sacrifice := position.Board().Piece(move.S1()).Type() != chess.Pawn && exchange(next, move.S2()) > captured
			switch {
			case sacrifice && after >= 45 && second < 95: // not when all is lost or won anyway
				mark = Brilliant
			case evaluations[i-1].Lead >= mistakeLoss && move.S2() != last: // taking back is no feat
				mark = Great
			default:
				mark = Best
			}
		case loss >= blunderLoss:
			mark = Blunder
		case loss >= mistakeLoss:
			mark = Mistake
		case loss >= inaccuracyLoss:
			mark = Inaccuracy
		}
		a.Marks = append(a.Marks, mark)
		sum[side] += min(max(103.1668*math.Exp(-0.04354*loss)-3.1669, 0), 100)
		count[side]++

		position, last = next, chess.NoSquare
		if captured > 0 {
			last = move.S2()
		}
	}
	a.WhiteAccuracy = sum[0] / max(count[0], 1)
	a.BlackAccuracy = sum[1] / max(count[1], 1)
	return a, nil
}

func findMove(position *chess.Position, move string) (*chess.Move, error) {
	for _, m := range position.ValidMoves() {
		if m.String() == move {
			return &m, nil
		}
	}
	return nil, ErrIllegalMove
}

// value counts a piece in pawns.
func value(p chess.Piece) int {
	switch p.Type() {
	case chess.Queen:
		return 9
	case chess.Rook:
		return 5
	case chess.Bishop, chess.Knight:
		return 3
	case chess.Pawn:
		return 1
	}
	return 0
}

// exchange returns what the side to move wins if both keep capturing on a square with their cheapest piece.
func exchange(position *chess.Position, square chess.Square) int {
	var cheapest *chess.Move
	for _, m := range position.ValidMoves() {
		if m.S2() == square && (cheapest == nil || value(position.Board().Piece(m.S1())) < value(position.Board().Piece(cheapest.S1()))) {
			cheapest = &m
		}
	}
	if cheapest == nil {
		return 0
	}
	return max(value(position.Board().Piece(square))-exchange(position.Update(cheapest), square), 0)
}
