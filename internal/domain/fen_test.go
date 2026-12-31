package domain

import (
	"testing"

	"github.com/corentings/chess/v2"
)

func fromFEN(t *testing.T, fen string) *chess.Position {
	t.Helper()
	option, err := chess.FEN(fen)
	if err != nil {
		t.Fatal(err)
	}
	return chess.NewGame(option).Position()
}
