// Package app contains the use cases. It talks to the outside world only
// through the ports in this file, which the adapters implement.
package app

import (
	"context"
	"time"

	"checkmate/internal/domain"
)

// Store runs a use case in one transaction.
type Store interface {
	// InTx commits only if work succeeds. These transactions run one at a time.
	InTx(ctx context.Context, work func(Tx) error) error
	// InReadTx shows work an unchanging state and rejects writes. It neither
	// waits for other transactions nor blocks them.
	InReadTx(ctx context.Context, work func(Tx) error) error
}

// Tx is the storage available inside a transaction. Methods that load a single
// thing return domain.ErrNotFound if it does not exist.
type Tx interface {
	Users
	Registration
	Friends
	Challenges
	Games
	Subscriptions
}

type Users interface {
	User(id int64) (domain.User, error)
	UserByName(name string) (domain.User, error) // ignores case, without deleted users
	AllUsers() ([]domain.User, error)            // without deleted users
	AddUser(u domain.User, inviterID int64) (id int64, err error)
	UpdateUser(u domain.User) error
	// EraseUser removes everything about a user but the row that their games need.
	EraseUser(id int64) error

	// SaveReset replaces any earlier reset token of the user.
	SaveReset(userID int64, tokenHash string, expiresAt time.Time) error
	UserByReset(tokenHash string, now time.Time) (domain.User, error)
	DeleteReset(userID int64) error

	RevokeSession(id string, expiresAt time.Time) error // also takes it off the list and ends its push subscription
	SessionRevoked(id string) (bool, error)
	DeleteExpiredSessions(now time.Time) error
	// Listed sessions only inform their user. One that is missing can still be valid.
	SaveSession(s Session, now time.Time) error                                          // adds it or updates the last use
	SessionUsed(id string) (time.Time, error)                                            // long ago if it is not listed
	TrimSessions(userID int64, keep int) error                                           // drops those unused for longest from the list
	DeleteSessionsOf(userID int64) error                                                 // from the list, with all push subscriptions
	Devices(userID int64, currentSession string, now time.Time) ([]domain.Device, error) // current one first, then latest use

	PasskeysOf(userID int64) ([]domain.Passkey, error) // oldest first
	PasskeyByCredential(credentialID []byte) (domain.Passkey, error)
	AddPasskey(p domain.Passkey) error
	UpdatePasskey(p domain.Passkey) error
	DeletePasskey(id int64) error
	DeletePasskeysOf(userID int64) error
}

type Registration interface {
	RegistrationMode() (domain.RegistrationMode, error)
	SetRegistrationMode(mode domain.RegistrationMode) error
	InviteRules() (domain.InviteRules, error)
	SetInviteRules(r domain.InviteRules) error
	Invites(now time.Time) ([]domain.Invite, error) // those that still work
	AddInvite(i domain.Invite, tokenHash string) error
	InviteByToken(tokenHash string, now time.Time) (domain.Invite, error)
	UseInvite(id int64) error // takes one use off
	DeleteInvite(id int64) error
	DeleteOldInvites(now time.Time) error
}

type Friends interface {
	Friends(userID int64) ([]domain.Friend, error) // with requests, by name
	// Friendship returns how userID sees otherID, or ErrNotFound if there is not even a request.
	Friendship(userID, otherID int64) (domain.FriendState, error)
	AddFriendRequest(fromID, toID int64, now time.Time) error
	AcceptFriend(fromID, toID int64) error
	DeleteFriend(userID, otherID int64) error // in both directions, with open challenges between them
}

type Challenges interface {
	Challenge(id int64, now time.Time) (domain.Challenge, error)
	ChallengesOf(userID int64, now time.Time) ([]domain.Challenge, error) // sent and received, newest first
	AddChallenge(c domain.Challenge) (id int64, err error)
	DeleteChallenge(id int64) error
	DeleteChallengesOf(userID int64) error
	DeleteExpiredChallenges(now time.Time) error
}

type Games interface {
	Game(id int64) (domain.Game, error)
	AddGame(g domain.Game) (id int64, err error)
	UpdateGame(g domain.Game) error // without the number of evaluated positions
	RunningGames(userID int64) ([]domain.Game, error)
	AllRunningGames() ([]domain.Game, error)
	// FinishedGames returns the latest first, with imported ones but without aborted ones.
	FinishedGames(userID int64, limit, offset int) ([]domain.Game, error)
	HasTimedGame(userID int64) (bool, error) // running
	Record(userID int64) (domain.Record, error)
	RatingHistory(userID int64) ([]domain.RatingPoint, error) // oldest first

	// NextToAnalyse returns a game with a position that was not evaluated yet, finished games first and
	// imported ones last. It leaves out some games.
	NextToAnalyse(except []int64) (domain.Game, error)
	WaitingImports(userID int64) (int, error)                       // imported games that are not analysed yet
	AddEvaluation(gameID int64, ply int, e domain.Evaluation) error // and counts it
	DropEvaluations(gameID int64, from int) error                   // of this position and all after it
	Evaluations(gameID int64) ([]domain.Evaluation, error)          // from the starting position on

	Messages(gameID int64) ([]domain.Message, error) // oldest first
	AddMessage(gameID int64, m domain.Message) error
}

type Subscriptions interface {
	// SaveSubscription replaces the earlier one of the session or with the same endpoint. It ends with the session.
	SaveSubscription(s Session, p domain.Subscription) error
	Subscriptions(userID int64, now time.Time) ([]domain.Subscription, error) // newest first
	DeleteSubscription(id int64) error
	DeleteSubscriptionOf(sessionID string) error
}

// Push sends notifications through the push services of the browser makers.
type Push interface {
	Key() string // public, for browsers
	// Send encrypts the payload. It fails with domain.ErrNotFound if the subscription has ended.
	Send(ctx context.Context, s domain.Subscription, payload []byte) error
}

// Ntfy sends notifications to a topic of an ntfy server.
type Ntfy interface {
	URL(topic string) string // where people subscribe
	Send(ctx context.Context, topic string, m Message, locale string) error
}

// Engine finds the best move in a position. It answers one question at a time.
type Engine interface {
	// Search thinks for a while about the position after the moves. It starts from a FEN, or empty from the
	// usual position. With an Elo above 0 it plays only that
	// well. The evaluation is from the view of the side to move.
	Search(ctx context.Context, start string, moves []string, elo int, think time.Duration) (domain.Evaluation, error)
}

// Hasher protects passwords.
type Hasher interface {
	Hash(password string) (string, error)
	Matches(hash, password string) bool
}

// PasskeyVerifier runs the passkey protocol for the website at an origin. Both
// methods return options for the browser and a function that checks its answer,
// which fails with domain.ErrPasskey if the answer is not genuine.
type PasskeyVerifier interface {
	Register(origin string, u domain.User, existing []domain.Passkey) (options any, finish FinishRegistration, err error)
	Login(origin string) (options any, finish FinishLogin, err error)
}

// FinishRegistration returns the new passkey without its owner and name.
type FinishRegistration func(answer []byte) (domain.Passkey, error)

// FinishLogin returns the used passkey with its new state. It passes on errors of find.
type FinishLogin func(answer []byte, find func(credentialID []byte) (domain.Passkey, error)) (domain.Passkey, error)
