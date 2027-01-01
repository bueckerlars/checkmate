package sqlite

import (
	"strconv"
	"strings"
	"time"

	"checkmate/internal/domain"
)

const selectUser = `SELECT u.id, u.username, u.password_hash, u.role, u.blocked, u.deleted, coalesce(i.username, ''), u.rating, u.rated_games, u.muted, u.ntfy_topic, u.ntfy_locale, u.onboarding, u.token_version
	FROM users u LEFT JOIN users i ON i.id = u.invited_by AND NOT i.deleted `

// words stores a list of simple words in one column.
type words []string

func (w *words) Scan(value any) error {
	text, _ := value.(string)
	*w = nil
	if text != "" {
		*w = strings.Split(text, ",")
	}
	return nil
}

func userFields(u *domain.User) []any {
	return []any{&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.Blocked, &u.Deleted, &u.InvitedBy, &u.Rating, &u.RatedGames, (*words)(&u.Muted), &u.NtfyTopic, &u.NtfyLocale, &u.Onboarding, &u.TokenVersion}
}

func (t tx) User(id int64) (domain.User, error) {
	return get(t, userFields, selectUser+`WHERE u.id = ?`, id)
}

func (t tx) UserByName(name string) (domain.User, error) {
	return get(t, userFields, selectUser+`WHERE u.username = ? AND NOT u.deleted`, name)
}

func (t tx) AllUsers() ([]domain.User, error) {
	return list(t, userFields, selectUser+`WHERE NOT u.deleted ORDER BY u.id`)
}

func (t tx) AddUser(u domain.User, inviterID int64) (int64, error) {
	return t.insert(`INSERT INTO users (username, password_hash, role, invited_by, rating, onboarding, token_version) VALUES (?, ?, ?, nullif(?, 0), ?, ?, ?)`,
		u.Username, u.PasswordHash, string(u.Role), inviterID, u.Rating, u.Onboarding, u.TokenVersion)
}

func (t tx) UpdateUser(u domain.User) error {
	return t.exec(`UPDATE users SET password_hash = ?, role = ?, blocked = ?, rating = ?, rated_games = ?, muted = ?, ntfy_topic = ?, ntfy_locale = ?, onboarding = ?, token_version = ? WHERE id = ?`,
		u.PasswordHash, string(u.Role), u.Blocked, u.Rating, u.RatedGames, strings.Join(u.Muted, ","), u.NtfyTopic, u.NtfyLocale, u.Onboarding, u.TokenVersion, u.ID)
}

func (t tx) EraseUser(id int64) error {
	for _, query := range []string{
		`DELETE FROM messages WHERE user_id = ?1`,
		`DELETE FROM challenges WHERE from_id = ?1 OR to_id = ?1`,
		`DELETE FROM friendships WHERE from_id = ?1 OR to_id = ?1`,
		`DELETE FROM push_subscriptions WHERE user_id = ?1`,
		`DELETE FROM sessions WHERE user_id = ?1`,
		`DELETE FROM passkeys WHERE user_id = ?1`,
		`DELETE FROM password_resets WHERE user_id = ?1`,
		`DELETE FROM invites WHERE created_by = ?1`,
		`UPDATE users SET username = '~' || id, password_hash = '', role = 'user', blocked = 0, deleted = 1, invited_by = NULL,
			muted = '', ntfy_topic = '', ntfy_locale = '', onboarding = '', token_version = token_version + 1 WHERE id = ?1`,
	} {
		if err := t.exec(query, id); err != nil {
			return err
		}
	}
	return nil
}

func (t tx) SaveReset(userID int64, tokenHash string, expiresAt time.Time) error {
	return t.exec(`INSERT OR REPLACE INTO password_resets VALUES (?, ?, ?)`, tokenHash, userID, expiresAt.Unix())
}

func (t tx) UserByReset(tokenHash string, now time.Time) (domain.User, error) {
	return get(t, userFields, selectUser+`JOIN password_resets r ON r.user_id = u.id WHERE r.token_hash = ? AND r.expires_at > ?`,
		tokenHash, now.Unix())
}

func (t tx) DeleteReset(userID int64) error {
	return t.exec(`DELETE FROM password_resets WHERE user_id = ?`, userID)
}

func (t tx) RegistrationMode() (domain.RegistrationMode, error) {
	return get(t, column[domain.RegistrationMode], `SELECT CASE WHEN EXISTS (SELECT 1 FROM users)
		THEN coalesce((SELECT value FROM settings WHERE key = 'registration'), ?) ELSE ? END`,
		string(domain.RegistrationInvite), string(domain.RegistrationSetup))
}

func (t tx) SetRegistrationMode(mode domain.RegistrationMode) error {
	return t.set("registration", string(mode))
}

func (t tx) set(key, value string) error {
	return t.exec(`INSERT OR REPLACE INTO settings VALUES (?, ?)`, key, value)
}

func (t tx) InviteRules() (domain.InviteRules, error) {
	return get(t, func(r *domain.InviteRules) []any { return []any{&r.Days, &r.Uses} }, `SELECT
		CAST(coalesce((SELECT value FROM settings WHERE key = 'invite_days'), 7) AS INTEGER),
		CAST(coalesce((SELECT value FROM settings WHERE key = 'invite_uses'), 1) AS INTEGER)`)
}

func (t tx) SetInviteRules(r domain.InviteRules) error {
	if err := t.set("invite_days", strconv.Itoa(r.Days)); err != nil {
		return err
	}
	return t.set("invite_uses", strconv.Itoa(r.Uses))
}

const selectInvite = `SELECT i.id, i.created_by, u.username, i.expires_at, i.uses FROM invites i JOIN users u ON u.id = i.created_by `

func inviteFields(i *domain.Invite) []any {
	return []any{&i.ID, &i.CreatedBy, &i.Creator, &i.ExpiresAt, &i.Uses}
}

func (t tx) Invites(now time.Time) ([]domain.Invite, error) {
	return list(t, inviteFields, selectInvite+`WHERE i.expires_at > ? AND i.uses > 0 ORDER BY i.id`, now.Unix())
}

func (t tx) AddInvite(i domain.Invite, tokenHash string) error {
	return t.exec(`INSERT INTO invites (token_hash, created_by, expires_at, uses) VALUES (?, ?, ?, ?)`, tokenHash, i.CreatedBy, i.ExpiresAt, i.Uses)
}

func (t tx) InviteByToken(tokenHash string, now time.Time) (domain.Invite, error) {
	return get(t, inviteFields, selectInvite+`WHERE i.token_hash = ? AND i.expires_at > ? AND i.uses > 0`, tokenHash, now.Unix())
}

func (t tx) UseInvite(id int64) error {
	return t.exec(`UPDATE invites SET uses = uses - 1 WHERE id = ?`, id)
}

func (t tx) DeleteInvite(id int64) error { return t.exec(`DELETE FROM invites WHERE id = ?`, id) }

func (t tx) DeleteOldInvites(now time.Time) error {
	return t.exec(`DELETE FROM invites WHERE expires_at <= ? OR uses <= 0`, now.Unix())
}
