package app

import (
	"math"
	"strings"
	"testing"
	"time"

	"checkmate/internal/domain"
)

func TestEffort(t *testing.T) {
	opening := strings.Fields("e2e4 e7e5 g1f3")
	middle := strings.Fields("e2e4 e7e5 g1f3 b8c6 f1b5 a7a6 b5a4 g8f6 e1g1 f8e7 a4c6")
	for name, c := range map[string]struct {
		moves   []string
		move    string
		choices int
		lead    float64
		elo     int
		want    float64
	}{
		"first move":       {nil, "e2e4", 20, 0, 2000, 0.4},
		"opening":          {opening, "b8c6", 29, 0, 2000, 0.4},
		"taking back":      {middle, "d7c6", 30, 0, 2000, 0.4},
		"only move":        {middle, "d7c6", 1, 0, 2000, 0.3},
		"hard":             {middle, "e8g8", 30, 0, 3190, 2},
		"usual":            {middle, "e8g8", 30, usualLead, 2000, 1},
		"easy":             {middle, "e8g8", 30, 50, 2000, 0.6},
		"hard for a weak":  {middle, "e8g8", 30, 0, 400, 1.23},
		"usual for a weak": {middle, "e8g8", 30, usualLead, 400, 1},
	} {
		if got := effort(domain.Game{Moves: c.moves, EngineElo: c.elo}, c.move, c.choices, c.lead); math.Abs(got-c.want) > 0.01 {
			t.Errorf("%s: %.2f, want %.2f", name, got, c.want)
		}
	}
}

func TestPause(t *testing.T) {
	g := domain.Game{Control: domain.Control{Initial: 600, Increment: 4}}
	if got := clockPause(g, 600_000, 1); got != 9500*time.Millisecond {
		t.Error(got)
	}
	var a App
	for range 1000 {
		if got := a.pause(g, 600_000, 2); got <= 0 || got > maxPause {
			t.Fatal(got)
		}
		if got := a.pause(g, 1000, 2); got <= 0 || got > 100*time.Millisecond {
			t.Fatal("almost no time left:", got)
		}
	}
}
