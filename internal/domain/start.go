package domain

import (
	"strings"
	"time"

	"github.com/corentings/chess/v2"
)

const maxImport = 600 // moves of both sides; the analysis takes half a second for each

// ParseStart checks a position in FEN from outside and returns it in its usual form, or an empty string for
// the usual start. Stockfish may crash on positions that cannot occur, so none of them gets through.
func ParseStart(fen string) (string, error) {
	if fen == "" {
		return "", nil
	}
	if strings.ContainsFunc(fen, func(r rune) bool { return r > 'z' }) { // the library cannot read them
		return "", ErrInvalidPosition
	}
	position, err := startPosition(fen)
	if err != nil || position.HalfMoveClock() > 100 {
		return "", ErrInvalidPosition
	}
	board := position.Board()
	count := map[chess.Piece]int{}
	for square, piece := range board.SquareMap() {
		count[piece]++
		if rank := square.Rank(); piece.Type() == chess.Pawn && (rank == chess.Rank1 || rank == chess.Rank8) {
			return "", ErrInvalidPosition
		}
	}
	for _, c := range []chess.Color{chess.White, chess.Black} {
		of := func(t chess.PieceType) int { return count[chess.NewPiece(t, c)] }
		// Every extra piece was a pawn. With more of them, the library runs out of space for the moves and panics.
		promoted := max(of(chess.Queen)-1, 0) + max(of(chess.Rook)-2, 0) + max(of(chess.Bishop)-2, 0) + max(of(chess.Knight)-2, 0)
		if of(chess.King) != 1 || of(chess.Pawn)+promoted > 8 {
			return "", ErrInvalidPosition
		}
	}
	if kingHangs(position) {
		return "", ErrInvalidPosition
	}

	// Many programs leave rights in a FEN that the pieces do not have any more.
	parts := strings.Fields(position.String())
	if len(parts[5]) > 4 {
		return "", ErrInvalidPosition
	}
	rights := ""
	for _, r := range []struct {
		letter     string
		king, rook chess.Square
		pieces     [2]chess.Piece
	}{
		{"K", chess.E1, chess.H1, [2]chess.Piece{chess.WhiteKing, chess.WhiteRook}},
		{"Q", chess.E1, chess.A1, [2]chess.Piece{chess.WhiteKing, chess.WhiteRook}},
		{"k", chess.E8, chess.H8, [2]chess.Piece{chess.BlackKing, chess.BlackRook}},
		{"q", chess.E8, chess.A8, [2]chess.Piece{chess.BlackKing, chess.BlackRook}},
	} {
		if strings.Contains(parts[2], r.letter) && board.Piece(r.king) == r.pieces[0] && board.Piece(r.rook) == r.pieces[1] {
			rights += r.letter
		}
	}
	if rights == "" {
		rights = "-"
	}
	parts[2] = rights
	if square := position.EnPassantSquare(); square != chess.NoSquare {
		pawn, behind, from := chess.BlackPawn, square-8, square+8 // White takes
		rank := chess.Rank6
		if position.Turn() == chess.Black {
			pawn, behind, from, rank = chess.WhitePawn, square+8, square-8, chess.Rank3
		}
		if square.Rank() != rank || board.Piece(behind) != pawn || board.Piece(square) != chess.NoPiece || board.Piece(from) != chess.NoPiece {
			parts[3] = "-"
		}
	}
	if fen = strings.Join(parts, " "); fen == chess.StartingPosition().String() {
		return "", nil
	}
	return fen, nil
}

// startPosition reads the first position of a game, see Game.Start.
func startPosition(start string) (*chess.Position, error) {
	if start == "" {
		return chess.StartingPosition(), nil
	}
	var position chess.Position
	err := position.UnmarshalText([]byte(start))
	return &position, err
}

// kingHangs reports whether the side to move could capture the king.
func kingHangs(position *chess.Position) bool {
	for _, m := range append(position.ValidMoves(), position.UnsafeMoves()...) { // a pinned piece gives check too
		if position.Board().Piece(m.S2()).Type() == chess.King {
			return true
		}
	}
	return false
}

// ImportGame returns a game from elsewhere, only to look at. It has no players and counts for nothing.
func ImportGame(owner int64, start string, moves []string, now time.Time) (Game, error) {
	start, err := ParseStart(start)
	if err != nil {
		return Game{}, err
	}
	if len(moves) > maxImport {
		return Game{}, ErrGameTooLong
	}
	g := Game{
		White: owner, Start: start, Moves: moves, WhiteOffer: -1, BlackOffer: -1, Result: Aborted, Reason: ByImport,
		TurnAt: now.UnixMilli(), CreatedAt: now.Unix(), EndedAt: now.Unix(),
	}
	_, err = g.position()
	return g, err
}

// StartFrom puts a new game into a position in which someone can still move.
func (g *Game) StartFrom(fen string) error {
	start, err := ParseStart(fen)
	if err != nil {
		return err
	}
	g.Start = start
	game, err := g.position()
	if err != nil {
		return err
	}
	if _, reason := outcome(game, g.Turn().Other()); reason != "" {
		return ErrGameOver
	}
	return nil
}
