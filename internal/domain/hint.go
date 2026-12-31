package domain

import (
	"strings"

	"github.com/corentings/chess/v2"
)

// Hint says what to look for in a position, without naming the move.
type Hint string

const (
	HintMate      Hint = "mate"
	HintMateSoon  Hint = "mate_soon"
	HintEscape    Hint = "escape" // the king is in check
	HintPromote   Hint = "promote"
	HintCapture   Hint = "capture" // wins material
	HintSacrifice Hint = "sacrifice"
	HintDanger    Hint = "danger" // a piece needs help
	HintCastle    Hint = "castle"
	HintCheck     Hint = "check"
	HintAttack    Hint = "attack" // makes a threat
	HintTrade     Hint = "trade"
	HintDevelop   Hint = "develop"
	HintPawn      Hint = "pawn"
	HintImprove   Hint = "improve"
)

// HintFor explains the best move after some moves from the starting position by what it does. The most urgent reason counts.
func HintFor(start string, moves []string, e Evaluation) (Hint, error) {
	position, err := startPosition(start)
	if err != nil {
		return "", err
	}
	for _, move := range moves {
		m, err := findMove(position, move)
		if err != nil {
			return "", err
		}
		position = position.Update(m)
	}
	best, err := findMove(position, e.Best)
	if err != nil {
		return "", err
	}
	next := position.Update(best)
	piece := position.Board().Piece(best.S1()).Type()
	won := value(position.Board().Piece(best.S2()))
	if best.HasTag(chess.EnPassant) {
		won = 1
	}
	won -= exchange(next, best.S2())
	first := chess.Rank1
	mate := e.Mate > 0
	if position.Turn() == chess.Black {
		first, mate = chess.Rank8, e.Mate < 0
	}
	minor := piece == chess.Knight || piece == chess.Bishop

	switch {
	case next.Status() == chess.Checkmate:
		return HintMate, nil
	case mate:
		return HintMateSoon, nil
	case kingHangs(passTurn(position)): // in check
		return HintEscape, nil
	case best.Promo() != chess.NoPieceType:
		return HintPromote, nil
	case won > 0:
		return HintCapture, nil
	case won < 0 && piece != chess.Pawn:
		return HintSacrifice, nil
	case threat(next) < threat(passTurn(position)):
		return HintDanger, nil
	case best.HasTag(chess.KingSideCastle) || best.HasTag(chess.QueenSideCastle):
		return HintCastle, nil
	case best.HasTag(chess.Check):
		return HintCheck, nil
	case threat(passTurn(next)) > threat(position):
		return HintAttack, nil
	case best.HasTag(chess.Capture):
		return HintTrade, nil
	case minor && best.S1().Rank() == first:
		return HintDevelop, nil
	case piece == chess.Pawn:
		return HintPawn, nil
	}
	return HintImprove, nil
}

// threat returns the most that the side to move can win by capturing on one square.
func threat(position *chess.Position) int {
	most := 0
	for square := range position.Board().SquareMap() {
		most = max(most, exchange(position, square))
	}
	return most
}

// passTurn returns the position with the other side to move. The library's ChangeTurn would change the
// position itself and keep its old list of moves.
func passTurn(position *chess.Position) *chess.Position {
	parts := strings.Fields(position.String())
	parts[1] = map[string]string{"w": "b", "b": "w"}[parts[1]]
	parts[3] = "-" // en passant is over
	var passed chess.Position
	if err := passed.UnmarshalText([]byte(strings.Join(parts, " "))); err != nil {
		return position // cannot happen, and a vaguer hint does no harm
	}
	return &passed
}
