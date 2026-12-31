package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var start = time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)

func newGame(c Control) *Game {
	g := NewGame(1, 2, Settings{Color: White, Control: c, Rated: true}, false, start)
	return &g
}

func expect(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("error %v, want %v", got, want)
	}
}

func (g *Game) mustPlay(t *testing.T, now time.Time, moves string) {
	t.Helper()
	for _, m := range strings.Fields(moves) {
		if err := g.Play(g.Turn(), m, now); err != nil {
			t.Fatalf("%s after %v: %v", m, g.Moves, err)
		}
	}
}

func TestGamesEndByThemselves(t *testing.T) {
	shuffle := strings.Repeat("b1c3 b8c6 c3b1 c6b8 ", 2)
	for name, c := range map[string]struct {
		moves  string
		result Result
		reason Reason
	}{
		"mate":       {"f2f3 e7e5 g2g4 d8h4", BlackWins, ByMate},
		"repetition": {shuffle, Drawn, ByRepetition},
		"stalemate":  {"e2e3 a7a5 d1h5 a8a6 h5a5 h7h5 h2h4 a6h6 a5c7 f7f6 c7d7 e8f7 d7b7 d8d3 b7b8 d3h7 b8c8 f7g6 c8e6", Drawn, ByStalemate},
	} {
		t.Run(name, func(t *testing.T) {
			g := newGame(Control{})
			g.mustPlay(t, start, c.moves)
			if g.Result != c.result || g.Reason != c.reason {
				t.Errorf("%q by %q", g.Result, g.Reason)
			}
			expect(t, g.Play(g.Turn(), "a2a3", start), ErrGameOver)
		})
	}
}

func TestIllegalMoves(t *testing.T) {
	g := newGame(Control{})
	expect(t, g.Play(White, "e2e5", start), ErrIllegalMove)
	expect(t, g.Play(White, "nonsense", start), ErrIllegalMove)
	expect(t, g.Play(Black, "e7e5", start), ErrNotYourTurn)
	g.mustPlay(t, start, "a2a4 b7b5 a4b5 a7a6 b5a6 c8b7 a6b7 h7h6")
	expect(t, g.Play(White, "b7a8", start), ErrIllegalMove) // without saying which piece it becomes
	expect(t, g.Play(White, "b7a8n", start), nil)
}

func TestClocks(t *testing.T) {
	g := newGame(Control{Initial: 60, Increment: 2})
	g.mustPlay(t, start.Add(30*time.Second), "e2e4") // first moves are free
	g.mustPlay(t, start.Add(60*time.Second), "e7e5")
	now := start.Add(70 * time.Second)
	if w, b := g.Clocks(now); w != 50_000 || b != 60_000 {
		t.Fatalf("clocks %d, %d", w, b)
	}
	g.mustPlay(t, now, "g1f3")
	if g.WhiteMS != 52_000 {
		t.Errorf("white has %d after the increment", g.WhiteMS)
	}
	if g.Expire(now.Add(60*time.Second - time.Millisecond)) {
		t.Fatal("ended too early")
	}
	if !g.Expire(now.Add(60*time.Second)) || g.Result != WhiteWins || g.Reason != ByTime || g.BlackMS != 0 || g.WhiteMS != 52_000 {
		t.Errorf("%+v", g)
	}
}

func TestTimeoutAgainstBareKingIsADraw(t *testing.T) {
	g := newGame(Control{Initial: 60})
	// White loses everything but the king.
	g.mustPlay(t, start, `a2a3 e7e5 b2b3 f8a3 c1a3 d8g5 a3f8 g5d2 e1d2 e8f8 d2c3 g8f6 c3b2 f6e4 b1c3 e4c3 b2c3 b8c6
		a1a7 a8a7 d1d7 c8d7 b3b4 c6b4 c3b4 a7a2 c2c4 a2c2 c4c5 c2c5 b4c5 h7h5 e2e4 h8h6 f1b5 d7b5 c5b5 h6b6 b5c4 b6b2
		g1f3 b2f2 f3e5 f2g2 e5f7 f8f7 h1f1 f7e6 f1f6 g7f6 h2h4 g2g4 c4d3 g4e4 d3c3 e4h4`)
	if g.Turn() != White {
		t.Fatal("setup")
	}
	g.mustPlay(t, start, "c3d3")
	if !g.Expire(start.Add(time.Minute)) || g.Result != Drawn || g.Reason != ByTime {
		t.Errorf("%q by %q", g.Result, g.Reason)
	}
}

func TestTimedGameWithoutFirstMoveIsAborted(t *testing.T) {
	g := newGame(Control{Initial: 600})
	if g.Expire(start.Add(119*time.Second)) || !g.Expire(start.Add(2*time.Minute)) || g.Result != Aborted {
		t.Errorf("%+v", g)
	}
	untimed := newGame(Control{})
	if untimed.Expire(start.AddDate(1, 0, 0)) {
		t.Error("a game without a limit ended")
	}
}

func TestDrawOffers(t *testing.T) {
	g := newGame(Control{})
	expect(t, g.OfferDraw(White, start), ErrCannotOfferDraw) // nothing was played
	g.mustPlay(t, start, "e2e4 e7e5")
	expect(t, g.OfferDraw(White, start), nil)
	expect(t, g.OfferDraw(White, start), ErrCannotOfferDraw)
	expect(t, g.DeclineDraw(White), ErrGameOver) // their own
	expect(t, g.DeclineDraw(Black), nil)
	expect(t, g.OfferDraw(White, start), ErrCannotOfferDraw) // only once per move
	g.mustPlay(t, start, "g1f3 b8c6")
	expect(t, g.OfferDraw(White, start), nil)
	g.mustPlay(t, start, "f1c4")
	if g.Offer != White {
		t.Error("the own move took the offer back")
	}
	expect(t, g.OfferDraw(Black, start), nil)
	if g.Result != Drawn || g.Reason != ByAgreement {
		t.Errorf("%q by %q", g.Result, g.Reason)
	}
}

func TestAbortAndClaim(t *testing.T) {
	g := newGame(Control{})
	g.mustPlay(t, start, "e2e4 e7e5")
	expect(t, g.Abort(start), ErrCannotAbort)
	expect(t, g.Claim(Black, start.Add(claimTime-time.Second)), ErrCannotClaim)
	expect(t, g.Claim(White, start.Add(claimTime)), ErrCannotClaim) // it is their turn
	expect(t, g.Claim(Black, start.Add(claimTime)), nil)
	if g.Result != BlackWins || g.Reason != ByLeaving {
		t.Errorf("%q by %q", g.Result, g.Reason)
	}
}

func TestEloChange(t *testing.T) {
	for _, c := range []struct {
		rating, games, opponent int
		score                   float64
		want                    int
	}{
		{1200, 0, 1200, 1, 20},
		{1200, 30, 1200, 1, 10},
		{1200, 0, 1200, 0.5, 0},
		{1200, 0, 1600, 1, 36},
		{1600, 30, 1200, 0, -18},
		{100, 0, 100, 0, 0}, // the lowest there is
	} {
		if got := EloChange(c.rating, c.games, c.opponent, c.score); got != c.want {
			t.Errorf("%+v: %d", c, got)
		}
	}
}

func TestTakeBack(t *testing.T) {
	g := newGame(Control{Initial: 300})
	g.Trainer = true
	g.mustPlay(t, start, "e2e4 e7e5 g1f3")
	expect(t, g.TakeBack(White, start.Add(10*time.Second)), nil) // before the answer
	if len(g.Moves) != 2 || g.BlackMS != 290_000 {
		t.Errorf("%v, %d ms", g.Moves, g.BlackMS)
	}
	expect(t, g.TakeBack(White, start.Add(20*time.Second)), nil) // with the answer
	if len(g.Moves) != 0 {
		t.Error(g.Moves)
	}
	expect(t, g.TakeBack(White, start), ErrCannotTakeBack)
	g.mustPlay(t, start, "e2e4")
	expect(t, g.TakeBack(Black, start), ErrCannotTakeBack) // has not moved yet
	g.Trainer = false
	expect(t, g.TakeBack(White, start), ErrCannotTakeBack)
}

func TestAnalyse(t *testing.T) {
	for _, c := range []struct {
		name, moves string
		evaluations []Evaluation
		want        Mark // of the last move
	}{
		{"best", "e2e4", []Evaluation{{CP: 20, Best: "e2e4", Lead: 1}, {CP: 20}}, Best},
		{"best, whatever a second look says", "e2e4", []Evaluation{{CP: 300, Best: "e2e4"}, {}}, Best},
		{"good", "d2d4", []Evaluation{{CP: 20, Best: "e2e4"}, {CP: 10}}, Good},
		{"inaccuracy", "d2d4", []Evaluation{{CP: 20, Best: "e2e4"}, {CP: -50}}, Inaccuracy},
		{"mistake", "d2d4", []Evaluation{{CP: 20, Best: "e2e4"}, {CP: -110}}, Mistake},
		{"blunder", "d2d4", []Evaluation{{CP: 20, Best: "e2e4"}, {CP: -400}}, Blunder},
		{"blunder of Black", "e2e4 f7f6", []Evaluation{{}, {CP: 20, Best: "e7e5"}, {CP: 400}}, Blunder},
		{"only good move", "e2e4 e7e5 d1h5 b8c6", []Evaluation{{}, {}, {}, {CP: 10, Best: "b8c6", Lead: 30}, {CP: 10}}, Great},
		{"taking back", "e2e4 d7d5 e4d5 d8d5", []Evaluation{{}, {}, {}, {CP: 10, Best: "d8d5", Lead: 30}, {CP: 10}}, Best},
		// The knight takes a pawn and leaves itself and the queen behind.
		{"sacrifice", "e2e4 e7e5 g1f3 d7d6 f1c4 c8g4 b1c3 g7g6 f3e5", []Evaluation{{}, {}, {}, {}, {}, {}, {}, {}, {CP: 300, Best: "f3e5", Lead: 20}, {CP: 300}}, Brilliant},
		{"sacrifice in a lost position", "e2e4 e7e5 g1f3 d7d6 f3e5", []Evaluation{{}, {}, {}, {}, {CP: -500, Best: "f3e5"}, {CP: -500}}, Best},
		{"sacrifice when all wins", "e2e4 e7e5 g1f3 d7d6 f3e5", []Evaluation{{}, {}, {}, {}, {Mate: 3, Best: "f3e5"}, {Mate: 2}}, Best},
		{"defended piece", "e2e4 e7e5 g1f3 b8c6 f1b5 a7a6 b5c6", []Evaluation{{}, {}, {}, {}, {}, {}, {Best: "b5c6"}, {}}, Best},
	} {
		a, err := Analyse("", strings.Fields(c.moves), c.evaluations)
		if err != nil || a.Marks[len(a.Marks)-1] != c.want {
			t.Errorf("%s: %v, %v, want %s", c.name, a.Marks, err, c.want)
		}
	}
	a, err := Analyse("", []string{"e2e4", "e7e5"}, []Evaluation{{CP: 0}, {CP: 10}, {CP: 0}})
	if err != nil || a.WhiteAccuracy < 99 || a.BlackAccuracy < 95 {
		t.Errorf("%+v, %v", a, err)
	}
	if _, err = Analyse("", nil, nil); err != nil {
		t.Error(err)
	}
}

func TestHintFor(t *testing.T) {
	for _, c := range []struct {
		moves, best string
		mate        int
		want        Hint
	}{
		{"f2f3 e7e5 g2g4", "d8h4", -1, HintMate},
		{"f2f3 e7e5", "g2g4", -1, HintPawn}, // the mate of the other side
		{"e2e4 e7e5", "g1f3", 3, HintMateSoon},
		{"e2e4 f7f6 d1h5", "g7g6", 0, HintEscape},
		{"e2e4 d7d5", "e4d5", 0, HintTrade}, // the queen takes back
		{"e2e4 e7e5 g1f3 d7d6 f3e5 a7a6", "e5f3", 0, HintDanger},
		{"e2e4 e7e5 g1f3 a7a6", "f3e5", 0, HintCapture},
		{"e2e4 e7e5 g1f3 d7d6", "f3e5", 0, HintSacrifice},
		{"e2e4 e7e5 g1f3 b8c6 f1c4 f8c5", "e1g1", 0, HintCastle},
		{"e2e4 d7d6 a2a3 a7a6", "f1b5", 0, HintSacrifice},
		{"e2e4 d7d6 a2a3 h7h6", "f1b5", 0, HintCheck},
		{"e2e4 e7e5", "g1f3", 0, HintAttack},
		{"", "g1f3", 0, HintDevelop},
		{"", "e2e4", 0, HintPawn},
		{"g1f3 g8f6 h1g1 a7a6", "g1h1", 0, HintImprove},
		{"a2a4 b7b5 a4b5 a7a6 b5a6 c8b7 a6b7 h7h6", "b7a8n", 0, HintPromote},
	} {
		got, err := HintFor("", strings.Fields(c.moves), Evaluation{Best: c.best, Mate: c.mate})
		if err != nil || got != c.want {
			t.Errorf("%s, then %s: %q, %v, want %q", c.moves, c.best, got, err, c.want)
		}
	}
}

func TestPGN(t *testing.T) {
	g := newGame(Control{Initial: 300, Increment: 3})
	g.mustPlay(t, start, "f2f3 e7e5 g2g4 d8h4")
	pgn, err := g.PGN("anna", `b"ob`)
	expect(t, err, nil)
	for _, part := range []string{`[Black "b\"ob"]`, `[Date "2026.12.31"]`, `[TimeControl "300+3"]`, "\n1. f3 e5 2. g4 Qh4# 0-1\n"} {
		if !strings.Contains(pgn, part) {
			t.Errorf("%s is missing in\n%s", part, pgn)
		}
	}
}

func TestDeadPositions(t *testing.T) {
	for fen, dead := range map[string]bool{
		"8/8/4k3/8/8/4K3/8/8 w - - 0 1":    true,
		"8/8/4k3/8/8/3NK3/8/8 w - - 0 1":   true,
		"8/8/4k3/8/8/3NKN2/8/8 w - - 0 1":  false,
		"8/8/3bk3/8/8/4K1B1/8/8 w - - 0 1": true,
		"8/8/3bk3/8/8/4KB2/8/8 w - - 0 1":  false,
		"8/8/4k3/8/8/4KP2/8/8 w - - 0 1":   false,
	} {
		if got := deadPosition(fromFEN(t, fen)); got != dead {
			t.Errorf("%s: %t", fen, got)
		}
	}
}
