package domain

import "time"

const (
	MinEngineElo = 400
	MaxEngineElo = 3190
	// Stockfish knows its own strength only from here on. Below, it is a guess, so nothing there is rated.
	MinRatedElo = 1320

	MaxChallenges = 20 // open ones that one person sent
	MaxImports    = 3  // of one person that still wait for their analysis
)

// Control is the time control. Without an initial time there is no limit.
type Control struct {
	Initial   int // seconds
	Increment int // seconds per move
}

func (c Control) Timed() bool { return c.Initial > 0 }

func (c Control) Check() error {
	if !c.Timed() {
		if c != (Control{}) {
			return ErrInvalid
		}
		return nil
	}
	if c.Initial < 60 || c.Initial > 3*60*60 || c.Increment < 0 || c.Increment > 180 {
		return ErrInvalid
	}
	return nil
}

// Settings are what players agree on before a game.
type Settings struct {
	Color   Color // of whoever proposes the game, or empty for a random one
	Control Control
	Rated   bool
}

func (s Settings) Check() error {
	if s.Color != "" && s.Color != White && s.Color != Black {
		return ErrInvalid
	}
	return s.Control.Check()
}

// Challenge is an open proposal to play.
type Challenge struct {
	ID       int64
	FromID   int64
	ToID     int64
	FromName string
	ToName   string
	Settings
	ExpiresAt int64 // Unix time
}

// ChallengeTime is how long a challenge stays open. Timed games need both players at once.
func ChallengeTime(c Control) time.Duration {
	if c.Timed() {
		return 10 * time.Minute
	}
	return 7 * 24 * time.Hour
}

// Friend is a user as another one sees them in the list of friends and requests.
type Friend struct {
	ID       int64
	Username string
	Rating   int
	State    FriendState
}

type FriendState string

const (
	FriendAccepted FriendState = "friend"
	FriendIncoming FriendState = "incoming" // waits for my answer
	FriendOutgoing FriendState = "outgoing"
)
