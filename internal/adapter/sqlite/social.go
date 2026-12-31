package sqlite

import (
	"time"

	"checkmate/internal/domain"
)

func (t tx) Friends(userID int64) ([]domain.Friend, error) {
	return list(t, func(f *domain.Friend) []any { return []any{&f.ID, &f.Username, &f.Rating, &f.State} },
		`SELECT u.id, u.username, u.rating, CASE WHEN f.accepted THEN 'friend' WHEN f.to_id = ?1 THEN 'incoming' ELSE 'outgoing' END
		FROM friendships f JOIN users u ON u.id = CASE WHEN f.from_id = ?1 THEN f.to_id ELSE f.from_id END
		WHERE f.from_id = ?1 OR f.to_id = ?1 ORDER BY u.username`, userID)
}

func (t tx) Friendship(userID, otherID int64) (domain.FriendState, error) {
	return get(t, column[domain.FriendState],
		`SELECT CASE WHEN accepted THEN 'friend' WHEN to_id = ?1 THEN 'incoming' ELSE 'outgoing' END FROM friendships
		WHERE from_id = ?1 AND to_id = ?2 OR from_id = ?2 AND to_id = ?1`, userID, otherID)
}

func (t tx) AddFriendRequest(fromID, toID int64, now time.Time) error {
	return t.exec(`INSERT INTO friendships (from_id, to_id, created_at) VALUES (?, ?, ?)`, fromID, toID, now.Unix())
}

func (t tx) AcceptFriend(fromID, toID int64) error {
	return t.exec(`UPDATE friendships SET accepted = 1 WHERE from_id = ? AND to_id = ?`, fromID, toID)
}

func (t tx) DeleteFriend(userID, otherID int64) error {
	if err := t.exec(`DELETE FROM friendships WHERE from_id = ?1 AND to_id = ?2 OR from_id = ?2 AND to_id = ?1`, userID, otherID); err != nil {
		return err
	}
	return t.exec(`DELETE FROM challenges WHERE from_id = ?1 AND to_id = ?2 OR from_id = ?2 AND to_id = ?1`, userID, otherID)
}

const selectChallenge = `SELECT c.id, c.from_id, c.to_id, f.username, t.username, c.color, c.initial, c.increment, c.rated, c.expires_at
	FROM challenges c JOIN users f ON f.id = c.from_id JOIN users t ON t.id = c.to_id `

func challengeFields(c *domain.Challenge) []any {
	return []any{&c.ID, &c.FromID, &c.ToID, &c.FromName, &c.ToName, &c.Color, &c.Control.Initial, &c.Control.Increment, &c.Rated, &c.ExpiresAt}
}

func (t tx) Challenge(id int64, now time.Time) (domain.Challenge, error) {
	return get(t, challengeFields, selectChallenge+`WHERE c.id = ? AND c.expires_at > ?`, id, now.Unix())
}

func (t tx) ChallengesOf(userID int64, now time.Time) ([]domain.Challenge, error) {
	return list(t, challengeFields, selectChallenge+`WHERE (c.from_id = ?1 OR c.to_id = ?1) AND c.expires_at > ?2 ORDER BY c.id DESC`, userID, now.Unix())
}

func (t tx) AddChallenge(c domain.Challenge) (int64, error) {
	return t.insert(`INSERT INTO challenges (from_id, to_id, color, initial, increment, rated, expires_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		c.FromID, c.ToID, string(c.Color), c.Control.Initial, c.Control.Increment, c.Rated, c.ExpiresAt)
}

func (t tx) DeleteChallenge(id int64) error { return t.exec(`DELETE FROM challenges WHERE id = ?`, id) }

func (t tx) DeleteChallengesOf(userID int64) error {
	return t.exec(`DELETE FROM challenges WHERE from_id = ?1 OR to_id = ?1`, userID)
}

func (t tx) DeleteExpiredChallenges(now time.Time) error {
	return t.exec(`DELETE FROM challenges WHERE expires_at <= ?`, now.Unix())
}
