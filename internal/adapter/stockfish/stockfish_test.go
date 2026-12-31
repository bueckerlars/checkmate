package stockfish

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"checkmate/internal/domain"
)

func TestReadScore(t *testing.T) {
	var e domain.Evaluation
	for line, want := range map[string]domain.Evaluation{
		"info depth 9 score cp -31 nodes 4000 pv e2e4": {CP: -31},
		"info depth 9 score mate -2 pv e2e4":           {Mate: -2},
		"info string score of nothing":                 {CP: 7},
	} {
		e = domain.Evaluation{CP: 7}
		if readScore(strings.Fields(line), &e); e != want {
			t.Errorf("%s: %+v", line, e)
		}
	}
}

// find returns the engine of this computer. CI must have one.
func find(t *testing.T) string {
	t.Helper()
	path, err := exec.LookPath("stockfish")
	if own := os.Getenv("CHECKMATE_STOCKFISH_PATH"); own != "" {
		path, err = own, nil
	}
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skip("Stockfish is not installed")
	}
	return path
}

func TestStockfish(t *testing.T) {
	e := New(find(t), 10)
	defer e.Close()
	mateInOne := strings.Fields("f2f3 e7e5 g2g4")
	got, err := e.Search(t.Context(), "", mateInOne, 0, 100*time.Millisecond)
	if err != nil || got.Best != "d8h4" || got.Mate != 1 || got.Lead < 10 || got.Line != "d8h4" {
		t.Fatalf("%+v, %v", got, err)
	}
	if got, err = e.Search(t.Context(), "", append(mateInOne, "d8h4"), 0, 100*time.Millisecond); err != nil || got.Best != "" {
		t.Errorf("%+v, %v", got, err)
	}
	if got, err = e.Search(t.Context(), "", strings.Fields("e2e4 f7f6 d1h5"), 0, 100*time.Millisecond); err != nil || got.Best != "g7g6" || got.Lead != 0 {
		t.Errorf("the only legal move: %+v, %v", got, err)
	}
	if got, err = e.Search(t.Context(), "", nil, 1320, 100*time.Millisecond); err != nil || got.Best == "" {
		t.Errorf("%+v, %v", got, err)
	}

	if got, err = e.Search(t.Context(), "", mateInOne, 1320, 100*time.Millisecond); err != nil || got.Lead < 10 {
		t.Errorf("the lead with an Elo: %+v, %v", got, err)
	}

	// A canceled search ends at once, and the next one starts a new process.
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err = e.Search(ctx, "", nil, 0, time.Minute); err == nil || time.Since(start) > 5*time.Second {
		t.Errorf("%v after %s", err, time.Since(start))
	}
	if _, err = e.Search(t.Context(), "", nil, 0, 50*time.Millisecond); err != nil {
		t.Error(err)
	}
}
