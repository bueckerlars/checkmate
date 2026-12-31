package domain

import "math"

// Evaluation is what the engine thinks of a position.
type Evaluation struct {
	CP   int    // hundredths of a pawn for White, if there is no mate
	Mate int    // moves until mate, negative if Black wins
	Best string // move as in e2e4, empty if the game is over
}

// Mark says how bad a move was.
type Mark string

const (
	Inaccuracy Mark = "inaccuracy"
	Mistake    Mark = "mistake"
	Blunder    Mark = "blunder"
)

// Analysis judges the evaluated part of a game.
type Analysis struct {
	Marks         []Mark // one per move
	WhiteAccuracy float64
	BlackAccuracy float64
}

// winChance turns an evaluation into White's chance to win in percent, with the formula of Lichess.
func (e Evaluation) winChance() float64 {
	switch {
	case e.Mate > 0:
		return 100
	case e.Mate < 0:
		return 0
	}
	return 50 + 50*(2/(1+math.Exp(-0.00368208*float64(e.CP)))-1)
}

// Analyse compares each position with the one before. The first evaluation belongs to the starting position.
func Analyse(evaluations []Evaluation) Analysis {
	var a Analysis
	var sum, count [2]float64
	for i := 1; i < len(evaluations); i++ {
		loss := evaluations[i-1].winChance() - evaluations[i].winChance()
		side := (i - 1) % 2
		if side == 1 {
			loss = -loss
		}
		loss = max(loss, 0)
		var mark Mark
		switch {
		case loss >= 15:
			mark = Blunder
		case loss >= 10:
			mark = Mistake
		case loss >= 5:
			mark = Inaccuracy
		}
		a.Marks = append(a.Marks, mark)
		sum[side] += min(max(103.1668*math.Exp(-0.04354*loss)-3.1669, 0), 100)
		count[side]++
	}
	a.WhiteAccuracy = sum[0] / max(count[0], 1)
	a.BlackAccuracy = sum[1] / max(count[1], 1)
	return a
}
