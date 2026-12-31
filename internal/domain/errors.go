// Package domain holds the entities and rules of the app. It knows nothing
// about storage, HTTP or any other technology.
package domain

// Kind is the category of an error.
type Kind int

const (
	KindInvalid Kind = iota
	KindUnauthenticated
	KindForbidden
	KindNotFound
	KindConflict
	KindTooManyRequests
	KindUnavailable
)

// Error is a failure the user can do something about. The frontend translates its code.
type Error struct {
	Kind Kind
	Code string
}

func (e Error) Error() string { return e.Code }

var (
	ErrNotFound      = Error{KindNotFound, "not_found"}
	ErrForbidden     = Error{KindForbidden, "forbidden"}
	ErrInvalid       = Error{KindInvalid, "invalid_input"}
	ErrBadLink       = Error{KindInvalid, "invalid_link"}
	ErrLoginRequired = Error{KindUnauthenticated, "login_required"}
	ErrBusy          = Error{KindUnavailable, "server_busy"}

	ErrLogin           = Error{KindUnauthenticated, "wrong_credentials"}
	ErrPassword        = Error{KindForbidden, "wrong_password"}
	ErrBlocked         = Error{KindForbidden, "account_blocked"}
	ErrTooManyAttempts = Error{KindTooManyRequests, "too_many_attempts"}
	ErrInvalidUsername = Error{KindInvalid, "invalid_username"}
	ErrUsernameTaken   = Error{KindConflict, "username_taken"}
	ErrPasswordLength  = Error{KindInvalid, "password_length"}
	ErrLastAdmin       = Error{KindConflict, "last_admin"}
	ErrPasskey         = Error{KindInvalid, "passkey_failed"}
	ErrTooManyPasskeys = Error{KindConflict, "too_many_passkeys"}
	ErrPush            = Error{KindUnavailable, "push_failed"}
	ErrNtfy            = Error{KindUnavailable, "ntfy_failed"}

	ErrUnknownUser       = Error{KindNotFound, "unknown_user"}
	ErrAlreadyFriends    = Error{KindConflict, "already_friends"}
	ErrAlreadyRequested  = Error{KindConflict, "already_requested"}
	ErrNotFriends        = Error{KindForbidden, "not_friends"}
	ErrTooManyChallenges = Error{KindConflict, "too_many_challenges"}
	ErrTimedGameRunning  = Error{KindConflict, "timed_game_running"}

	ErrInvalidPosition = Error{KindInvalid, "invalid_position"}
	ErrGameTooLong     = Error{KindInvalid, "game_too_long"}
	ErrTooManyImports  = Error{KindConflict, "too_many_imports"}
	ErrIllegalMove     = Error{KindInvalid, "illegal_move"}
	ErrNotYourTurn     = Error{KindConflict, "not_your_turn"}
	ErrGameOver        = Error{KindConflict, "game_over"}
	ErrGameRunning     = Error{KindConflict, "game_running"}
	ErrCannotAbort     = Error{KindConflict, "cannot_abort"}
	ErrCannotOfferDraw = Error{KindConflict, "cannot_offer_draw"}
	ErrCannotTakeBack  = Error{KindConflict, "cannot_take_back"}
	ErrNoHint          = Error{KindConflict, "no_hint"}
	ErrCannotClaim     = Error{KindConflict, "cannot_claim"}
	ErrTooManyMessages = Error{KindConflict, "too_many_messages"}
	ErrNoEngine        = Error{KindUnavailable, "no_engine"}
)
