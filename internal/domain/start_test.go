package domain

import (
	"strings"
	"testing"
)

const blackToMove = "4k3/8/8/8/8/8/4P3/4K3 b - - 0 30"

func TestParseStart(t *testing.T) {
	for fen, want := range map[string]string{
		"": "",
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1": "",
		blackToMove:                                                      blackToMove,
		"4k3/8/8/8/8/8/8/4K2R w KQkq - 0 1":                              "4k3/8/8/8/8/8/8/4K2R w K - 0 1",
		"4k3/8/8/8/8/8/4P3/4K3 w - e6 0 1":                               "4k3/8/8/8/8/8/4P3/4K3 w - - 0 1",
		"4k3/8/8/3Pp3/8/8/8/4K3 w - e6 0 1":                              "4k3/8/8/3Pp3/8/8/8/4K3 w - e6 0 1",
		"4k3/8/8/8/3Pp3/8/8/4K3 b - d3 0 1":                              "4k3/8/8/8/3Pp3/8/8/4K3 b - d3 0 1",
		"1QQ2K1k/Q3Q2p/Q5Q1/Q2Q4/Q4Q2/Q6Q/4Q3/1Q5Q b - - 0 1":            "invalid", // more moves than the library can hold
		"4k3/pppppppp/8/8/8/8/PPPPPPPP/2QQK3 w - - 0 1":                  "invalid",
		"4k3/pppppppp/8/8/8/8/PPPPPPP1/2QQK3 w - - 0 1":                  "4k3/pppppppp/8/8/8/8/PPPPPPP1/2QQK3 w - - 0 1",
		"QQQQQQQQ/Q7/8/8/8/7k/8/K7 w - - 0 1":                            "invalid",
		"nonsense":                                                       "invalid",
		"4ké3/8/8/8/8/8/8/4K3 w - - 0 1":                                 "invalid",
		"8/8/8/8/8/8/8/8 w - - 0 1":                                      "invalid", // no kings
		"4k3/8/8/8/8/8/8/3KK3 w - - 0 1":                                 "invalid",
		"4k2P/8/8/8/8/8/8/4K3 w - - 0 1":                                 "invalid", // pawn on the last rank
		"4k3/4R3/8/8/8/8/8/4K3 w - - 0 1":                                "invalid", // could take the king
		"4k3/8/8/8/8/8/4K3/8 w - - 101 90":                               "invalid",
		"4k3/8/8/8/8/8/4K3/8 w - - 0 1\nquit":                            "invalid",
		"4k3/8/8/8/8/QQQQQQQQ/QQQQQQQQ/4K3 b - - 0 1":                    "invalid",
		"4k3/8/8/8/8/8/4K3/8 w - - 0 99999":                              "invalid",
		"r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1":                           "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
		"rnbqkbnr/pppp1ppp/8/4p3/4P3/5N2/PPPP1PPP/RNBQKB1R b KQkq - 1 2": "rnbqkbnr/pppp1ppp/8/4p3/4P3/5N2/PPPP1PPP/RNBQKB1R b KQkq - 1 2",
	} {
		got, err := ParseStart(fen)
		if want == "invalid" {
			expect(t, err, ErrInvalidPosition)
		} else if err != nil || got != want {
			t.Errorf("%s: %q, %v", fen, got, err)
		}
	}
}

func TestGameFromPosition(t *testing.T) {
	g := newGame(Control{})
	expect(t, g.StartFrom("7k/5Q2/6K1/8/8/8/8/8 b - - 0 1"), ErrGameOver) // stalemate
	expect(t, g.StartFrom("4k3/8/8/8/8/8/8/4K3 w - - 0 1"), ErrGameOver)
	expect(t, g.StartFrom(blackToMove), nil)
	expect(t, g.Play(White, "e2e4", start), ErrNotYourTurn)
	g.mustPlay(t, start, "e8d7 e2e4")
	pgn, err := g.PGN("anna", "bob")
	expect(t, err, nil)
	if !strings.Contains(pgn, `[FEN "`+blackToMove+`"]`) || !strings.Contains(pgn, "\n30... Kd7 31. e4 *\n") {
		t.Error(pgn)
	}

	// The first move is a blunder of Black.
	a, err := Analyse(g.Start, g.Moves, []Evaluation{{}, {CP: 400, Best: "e2e4"}, {CP: 400}})
	if err != nil || a.Marks[0] != Blunder || a.Marks[1] != Best || a.WhiteAccuracy <= a.BlackAccuracy {
		t.Errorf("%+v, %v", a, err)
	}
	if hint, err := HintFor("4k3/8/8/8/8/8/4r3/4K3 w - - 0 1", nil, Evaluation{Best: "e1e2"}); err != nil || hint != HintEscape {
		t.Errorf("%s, %v", hint, err)
	}
}

func TestImportGame(t *testing.T) {
	g, err := ImportGame(1, "", strings.Fields("f2f3 e7e5 g2g4 d8h4"), start)
	expect(t, err, nil)
	if mated, err := g.Mated(); err != nil || !mated || g.ColorOf(1) != "" || g.Running() {
		t.Errorf("%+v, %v", g, err)
	}
	_, err = ImportGame(1, "", []string{"e2e5"}, start)
	expect(t, err, ErrIllegalMove)
	_, err = ImportGame(1, "", make([]string, maxImport+1), start)
	expect(t, err, ErrGameTooLong)
}
