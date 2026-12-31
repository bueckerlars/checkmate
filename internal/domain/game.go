package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/corentings/chess/v2"
)

const (
	firstMoveTime = 2 * time.Minute // in timed games, before the clocks run
	claimTime     = 14 * 24 * time.Hour
	MaxMessages   = 1000 // per game
	maxMessage    = 500  // characters
)

type Color string

const (
	White Color = "white"
	Black Color = "black"
)

func (c Color) Other() Color {
	if c == White {
		return Black
	}
	return White
}

// Result is how a game ended, as in PGN.
type Result string

const (
	Running   Result = ""
	WhiteWins Result = "1-0"
	BlackWins Result = "0-1"
	Drawn     Result = "1/2-1/2"
	Aborted   Result = "*"
)

func wins(c Color) Result {
	if c == White {
		return WhiteWins
	}
	return BlackWins
}

// Score returns the points of a side in a finished game.
func (r Result) Score(c Color) float64 {
	switch r {
	case Drawn:
		return 0.5
	case wins(c):
		return 1
	}
	return 0
}

// Reason says why a game ended.
type Reason string

const (
	ByMate       Reason = "checkmate"
	ByResigning  Reason = "resignation"
	ByTime       Reason = "timeout"
	ByLeaving    Reason = "abandoned" // no move for so long that the opponent claimed the win
	ByAbort      Reason = "aborted"
	ByAgreement  Reason = "agreement"
	ByStalemate  Reason = "stalemate"
	ByRepetition Reason = "repetition"
	ByFifty      Reason = "fifty_moves"
	ByMaterial   Reason = "insufficient_material"
	ByImport     Reason = "imported" // was played elsewhere, see ImportGame
)

// Game is a game between two people, or between one and the engine.
type Game struct {
	ID        int64
	White     int64 // user, 0 for the engine
	Black     int64
	EngineElo int // 0 between two people
	Control   Control
	Rated     bool
	Trainer   bool     // against the engine, with the analysis during the game
	Start     string   // first position as FEN, empty for the usual one
	Moves     []string // as in e2e4 or e7e8q
	WhiteMS   int64    // what was left on the clocks when the turn began
	BlackMS   int64
	TurnAt    int64 // Unix time in milliseconds
	Offer     Color // who offers a draw, or empty
	// After how many moves each side last offered one, so that nobody can keep asking. -1 for never.
	WhiteOffer  int
	BlackOffer  int
	Result      Result
	Reason      Reason
	WhiteRating int // before the game
	BlackRating int
	WhiteChange int
	BlackChange int
	CreatedAt   int64 // Unix time
	EndedAt     int64
	Analysed    int // how many positions the engine has evaluated
}

// NewGame starts a game. The one with proposed settings gets the color they asked for; random decides otherwise.
func NewGame(proposer, other int64, s Settings, random bool, now time.Time) Game {
	color := s.Color
	if color == "" {
		color = White
		if random {
			color = Black
		}
	}
	g := Game{
		White: proposer, Black: other, Control: s.Control, Rated: s.Rated, WhiteOffer: -1, BlackOffer: -1,
		WhiteMS: int64(s.Control.Initial) * 1000, BlackMS: int64(s.Control.Initial) * 1000,
		TurnAt: now.UnixMilli(), CreatedAt: now.Unix(),
	}
	if color == Black {
		g.White, g.Black = other, proposer
	}
	return g
}

func (g *Game) Running() bool { return g.Result == Running }

func (g *Game) WithEngine() bool { return g.EngineElo > 0 }

func (g *Game) Turn() Color { return g.TurnAfter(len(g.Moves)) }

// TurnAfter returns who moves after so many moves.
func (g *Game) TurnAfter(ply int) Color {
	if blackBegins := strings.Contains(g.Start, " b "); (ply%2 == 1) != blackBegins {
		return Black
	}
	return White
}

func (g *Game) Player(c Color) int64 {
	if c == White {
		return g.White
	}
	return g.Black
}

// ColorOf returns the side of a user, or an empty one for anyone else.
func (g *Game) ColorOf(userID int64) Color {
	switch {
	case userID == 0, g.Reason == ByImport: // the engine is nobody's account, and nobody plays in an imported game
		return ""
	case userID == g.White:
		return White
	case userID == g.Black:
		return Black
	}
	return ""
}

// EngineToMove reports whether the engine has to do something.
func (g *Game) EngineToMove() bool { return g.Running() && g.WithEngine() && g.Player(g.Turn()) == 0 }

// clocksRun is false until both sides have made a move.
func (g *Game) clocksRun() bool { return g.Control.Timed() && len(g.Moves) >= 2 }

func (g *Game) left(c Color) *int64 {
	if c == White {
		return &g.WhiteMS
	}
	return &g.BlackMS
}

// Clocks returns what both sides have left right now in milliseconds.
func (g *Game) Clocks(now time.Time) (white, black int64) {
	white, black = g.WhiteMS, g.BlackMS
	if g.Running() && g.clocksRun() {
		used := now.UnixMilli() - g.TurnAt
		if g.Turn() == White {
			white = max(white-used, 0)
		} else {
			black = max(black-used, 0)
		}
	}
	return
}

// Deadline returns when the game ends unless someone moves. It is false without a time limit.
func (g *Game) Deadline() (time.Time, bool) {
	if !g.Running() || !g.Control.Timed() {
		return time.Time{}, false
	}
	turn := time.UnixMilli(g.TurnAt)
	if !g.clocksRun() {
		return turn.Add(firstMoveTime), true
	}
	return turn.Add(time.Duration(*g.left(g.Turn())) * time.Millisecond), true
}

// Expire ends the game if its deadline has passed.
func (g *Game) Expire(now time.Time) bool {
	deadline, ok := g.Deadline()
	if !ok || now.Before(deadline) {
		return false
	}
	if !g.clocksRun() {
		g.end(Aborted, ByAbort, now)
		return true
	}
	turn := g.Turn()
	*g.left(turn) = 0
	result := wins(turn.Other())
	if position, err := g.position(); err == nil && !canWin(position.Position(), turn.Other()) {
		result = Drawn
	}
	g.end(result, ByTime, now)
	return true
}

func (g *Game) end(result Result, reason Reason, now time.Time) {
	if reason != ByTime { // freeze the clocks as they are
		g.WhiteMS, g.BlackMS = g.Clocks(now)
	}
	g.Result, g.Reason, g.Offer, g.EndedAt = result, reason, "", now.Unix()
}

// board returns the first position.
func (g *Game) board() (*chess.Game, error) {
	options := []func(*chess.Game){chess.IgnoreFivefoldRepetitionDraw(), chess.IgnoreSeventyFiveMoveRuleDraw(), chess.IgnoreInsufficientMaterialDraw()}
	if g.Start != "" {
		start, err := chess.FEN(g.Start)
		if err != nil {
			return nil, fmt.Errorf("game %d: %w", g.ID, err)
		}
		options = append(options, start)
	}
	return chess.NewGame(options...), nil
}

// position replays the moves.
func (g *Game) position() (*chess.Game, error) {
	game, err := g.board()
	if err != nil {
		return nil, err
	}
	for _, move := range g.Moves {
		if err := play(game, move); err != nil {
			return nil, fmt.Errorf("game %d: %w", g.ID, err)
		}
	}
	return game, nil
}

func play(game *chess.Game, move string) error {
	for _, m := range game.ValidMoves() {
		if m.String() == move {
			return game.Move(&m, nil)
		}
	}
	return ErrIllegalMove
}

// LegalMoves returns what the side to move can play.
func (g *Game) LegalMoves() ([]string, error) {
	game, err := g.position()
	if err != nil {
		return nil, err
	}
	var moves []string
	for _, m := range game.ValidMoves() {
		moves = append(moves, m.String())
	}
	return moves, nil
}

// Mated reports whether the side to move is checkmated.
func (g *Game) Mated() (bool, error) {
	game, err := g.position()
	return err == nil && game.Position().Status() == chess.Checkmate, err
}

// Play makes a move for a side. Call Expire first.
func (g *Game) Play(c Color, move string, now time.Time) error {
	if !g.Running() {
		return ErrGameOver
	}
	if c != g.Turn() {
		return ErrNotYourTurn
	}
	game, err := g.position()
	if err != nil {
		return err
	}
	if err := play(game, move); err != nil {
		return err
	}
	if g.clocksRun() {
		g.WhiteMS, g.BlackMS = g.Clocks(now)
		*g.left(c) += int64(g.Control.Increment) * 1000
	}
	g.Moves = append(g.Moves, move)
	g.TurnAt = now.UnixMilli()
	if g.Offer == c.Other() { // a move declines the offer of the opponent, one's own stays open
		g.Offer = ""
	}
	if result, reason := outcome(game, c); reason != "" {
		g.end(result, reason, now)
	}
	return nil
}

// outcome applies the rules that end a game by themselves after a move of c.
func outcome(game *chess.Game, c Color) (Result, Reason) {
	position := game.Position()
	switch position.Status() {
	case chess.Checkmate:
		return wins(c), ByMate
	case chess.Stalemate:
		return Drawn, ByStalemate
	}
	for _, method := range game.EligibleDraws() {
		switch method {
		case chess.ThreefoldRepetition:
			return Drawn, ByRepetition
		case chess.FiftyMoveRule:
			return Drawn, ByFifty
		}
	}
	if deadPosition(position) {
		return Drawn, ByMaterial
	}
	return Running, ""
}

// deadPosition reports whether nobody can win: a lone minor piece at most, or bishops on squares of one color.
func deadPosition(p *chess.Position) bool {
	knights, bishops := 0, [2]int{}
	for square, piece := range p.Board().SquareMap() {
		switch piece.Type() {
		case chess.King:
		case chess.Knight:
			knights++
		case chess.Bishop:
			bishops[(int(square.File())+int(square.Rank()))%2]++
		default:
			return false
		}
	}
	return knights+bishops[0]+bishops[1] <= 1 || knights == 0 && min(bishops[0], bishops[1]) == 0
}

// canWin reports whether a side has enough to win on time: more than a king with one minor piece.
func canWin(p *chess.Position, c Color) bool {
	color := chess.White
	if c == Black {
		color = chess.Black
	}
	minor := 0
	for _, piece := range p.Board().SquareMap() {
		if piece.Color() != color || piece.Type() == chess.King {
			continue
		}
		if piece.Type() != chess.Knight && piece.Type() != chess.Bishop {
			return true
		}
		minor++
	}
	return minor > 1
}

// TakeBack undoes the last move of a side and the answer to it. Only the trainer allows that.
// The time that was used stays used.
func (g *Game) TakeBack(c Color, now time.Time) error {
	if !g.Running() {
		return ErrGameOver
	}
	keep := len(g.Moves) - 1
	if c == g.Turn() {
		keep--
	}
	if !g.Trainer || keep < 0 {
		return ErrCannotTakeBack
	}
	g.WhiteMS, g.BlackMS = g.Clocks(now)
	g.Moves, g.TurnAt = g.Moves[:keep], now.UnixMilli()
	return nil
}

func (g *Game) Resign(c Color, now time.Time) error {
	if !g.Running() {
		return ErrGameOver
	}
	g.end(wins(c.Other()), ByResigning, now)
	return nil
}

// Abort cancels a game in which not everyone has made a move. It then counts for nothing.
func (g *Game) Abort(now time.Time) error {
	if !g.Running() {
		return ErrGameOver
	}
	if len(g.Moves) >= 2 {
		return ErrCannotAbort
	}
	g.end(Aborted, ByAbort, now)
	return nil
}

// OfferDraw offers a draw, or accepts the open offer of the opponent.
func (g *Game) OfferDraw(c Color, now time.Time) error {
	if !g.Running() {
		return ErrGameOver
	}
	if g.Offer == c.Other() {
		g.end(Drawn, ByAgreement, now)
		return nil
	}
	last := &g.WhiteOffer
	if c == Black {
		last = &g.BlackOffer
	}
	// One offer per move. Two moves on the board, because the opponent's does not count.
	if g.WithEngine() || len(g.Moves) < 2 || g.Offer == c || *last >= 0 && len(g.Moves) < *last+2 {
		return ErrCannotOfferDraw
	}
	g.Offer, *last = c, len(g.Moves)
	return nil
}

func (g *Game) DeclineDraw(c Color) error {
	if g.Offer != c.Other() {
		return ErrGameOver
	}
	g.Offer = ""
	return nil
}

// ClaimAt returns when a side can claim the win because the opponent does not move.
func (g *Game) ClaimAt(c Color) (time.Time, bool) {
	if !g.Running() || g.Control.Timed() || g.WithEngine() || g.Turn() == c {
		return time.Time{}, false
	}
	return time.UnixMilli(g.TurnAt).Add(claimTime), true
}

func (g *Game) Claim(c Color, now time.Time) error {
	at, ok := g.ClaimAt(c)
	if !ok || now.Before(at) {
		return ErrCannotClaim
	}
	g.end(wins(c), ByLeaving, now)
	return nil
}

// PGN writes the game in the format that other chess programs read.
func (g *Game) PGN(white, black string) (string, error) {
	var b strings.Builder
	tag := func(name, value string) { fmt.Fprintf(&b, "[%s %q]\n", name, value) }
	day := time.Unix(g.CreatedAt, 0).UTC().Format("2006.01.02")
	result := string(g.Result)
	if g.Running() {
		result = "*"
	}
	tag("Event", map[bool]string{true: "Rated game", false: "Casual game"}[g.Rated])
	tag("Site", "checkmate")
	tag("Date", day)
	tag("Round", "-")
	tag("White", white)
	tag("Black", black)
	tag("Result", result)
	tag("WhiteElo", fmt.Sprint(g.WhiteRating))
	tag("BlackElo", fmt.Sprint(g.BlackRating))
	control := "-"
	if g.Control.Timed() {
		control = fmt.Sprintf("%d+%d", g.Control.Initial, g.Control.Increment)
	}
	tag("TimeControl", control)
	if g.Reason != "" {
		tag("Termination", strings.ReplaceAll(string(g.Reason), "_", " "))
	}
	if g.Start != "" {
		tag("SetUp", "1")
		tag("FEN", g.Start)
	}
	b.WriteString("\n")

	game, err := g.board()
	if err != nil {
		return "", err
	}
	line := 0
	word := func(s string) {
		if line+1+len(s) > 80 { // the export format allows no longer lines
			b.WriteString("\n")
			line = 0
		} else if line > 0 {
			b.WriteString(" ")
			line++
		}
		b.WriteString(s)
		line += len(s)
	}
	for i, move := range g.Moves {
		before := game.Position()
		if err := play(game, move); err != nil {
			return "", fmt.Errorf("game %d: %w", g.ID, err)
		}
		number := strings.Fields(before.String())[5]
		if g.TurnAfter(i) == White {
			word(number + ".")
		} else if i == 0 {
			word(number + "...")
		}
		moves := game.Moves()
		word(chess.AlgebraicNotation{}.Encode(before, moves[len(moves)-1]))
	}
	word(result)
	b.WriteString("\n")
	return b.String(), nil
}

// Message belongs to the position that its author was looking at.
type Message struct {
	ID        int64
	UserID    int64
	Ply       int // moves on the board
	Text      string
	CreatedAt int64 // Unix time
}

func (g *Game) CheckMessage(m *Message) error {
	m.Text = strings.TrimSpace(m.Text)
	if m.Text == "" || len([]rune(m.Text)) > maxMessage || m.Ply < 0 || m.Ply > len(g.Moves) {
		return ErrInvalid
	}
	return nil
}
