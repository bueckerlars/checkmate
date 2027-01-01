package domain

import (
	"regexp"
	"slices"
	"unicode/utf8"
)

type User struct {
	ID           int64
	Username     string // of a deleted user one that nobody can choose
	PasswordHash string
	Role         Role
	Blocked      bool
	Deleted      bool     // only their games are left
	InvitedBy    string   // username, empty for those who came without an invite
	Rating       int      // Elo
	RatedGames   int      // finished
	Muted        []string // kinds of notifications they do not want
	NtfyTopic    string   // secret, empty while ntfy is off
	NtfyLocale   string
	Onboarding   string // next step of the introduction, empty once it is done
	TokenVersion int    // rises to end all sessions, for example with a new password
}

// SetPassword replaces the password and ends all sessions.
func (u *User) SetPassword(hash string) {
	u.PasswordHash = hash
	u.TokenVersion++
}

// Role says what a user may do besides playing.
type Role string

const (
	RoleAdmin   Role = "admin"
	RoleInviter Role = "inviter" // can also create invites
	RoleUser    Role = "user"
)

func (r Role) Check() error {
	if r != RoleAdmin && r != RoleInviter && r != RoleUser {
		return ErrInvalid
	}
	return nil
}

func (r Role) CanInvite() bool { return r == RoleAdmin || r == RoleInviter }

var validUsername = regexp.MustCompile(`^[A-Za-z0-9._-]{2,30}$`)

func CheckUsername(name string) error {
	if !validUsername.MatchString(name) {
		return ErrInvalidUsername
	}
	return nil
}

// CheckPassword limits passwords to 72 bytes because bcrypt refuses longer ones.
func CheckPassword(password string) error {
	if utf8.RuneCountInString(password) < 8 || len(password) > 72 {
		return ErrPasswordLength
	}
	return nil
}

// RegistrationMode says who may create an account.
type RegistrationMode string

const (
	RegistrationSetup  RegistrationMode = "setup" // until the first user exists, cannot be chosen
	RegistrationOpen   RegistrationMode = "open"
	RegistrationInvite RegistrationMode = "invite"
)

// Check reports whether an admin may choose the mode.
func (m RegistrationMode) Check() error {
	if m != RegistrationOpen && m != RegistrationInvite {
		return ErrInvalid
	}
	return nil
}

// Invite lets people register. Its token is only known to whoever holds the link.
type Invite struct {
	ID        int64
	CreatedBy int64
	Creator   string // username
	ExpiresAt int64  // Unix time
	Uses      int    // registrations that are left
}

// InviteRules apply to new invites.
type InviteRules struct {
	Days int
	Uses int
}

func (r InviteRules) Check() error {
	if r.Days < 1 || r.Days > 365 || r.Uses < 1 || r.Uses > 100 {
		return ErrInvalid
	}
	return nil
}

// What a notification can be about.
const (
	NoteChallenge = "challenge"
	NoteAccepted  = "accepted"
	NoteTurn      = "turn"
	NoteDraw      = "draw"
	NoteEnd       = "end"
	NoteChat      = "chat"
	NoteFriend    = "friend"
	NoteTest      = "test" // cannot be muted
)

// The steps of the introduction for new users, in order.
const (
	OnboardingFeatures      = "features"
	OnboardingNotifications = "notifications"
	OnboardingStyle         = "style"
)

// CheckOnboarding accepts a step, or nothing for the end.
func CheckOnboarding(step string) error {
	if !slices.Contains([]string{OnboardingFeatures, OnboardingNotifications, OnboardingStyle, ""}, step) {
		return ErrInvalid
	}
	return nil
}

func CheckMuted(kinds []string) error {
	all := []string{NoteChallenge, NoteAccepted, NoteTurn, NoteDraw, NoteEnd, NoteChat, NoteFriend}
	if len(kinds) > len(all) || slices.ContainsFunc(kinds, func(k string) bool { return !slices.Contains(all, k) }) {
		return ErrInvalid
	}
	return nil
}
