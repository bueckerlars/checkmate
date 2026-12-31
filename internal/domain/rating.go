package domain

import "math"

const (
	StartRating = 1200
	minRating   = 100
	newGames    = 30 // as long as someone is new, their rating moves faster
)

// EloChange returns how much a rated game changes a rating. The score is 1 for a win and 0.5 for a draw.
func EloChange(rating, ratedGames, opponent int, score float64) int {
	k := 20.0
	if ratedGames < newGames {
		k = 40
	}
	expected := 1 / (1 + math.Pow(10, float64(opponent-rating)/400))
	return max(int(math.Round(k*(score-expected))), minRating-rating)
}

// RatingPoint is a rating after a game.
type RatingPoint struct {
	At     int64 // Unix time
	Rating int
}

// Record counts finished games.
type Record struct{ Won, Drawn, Lost int }
