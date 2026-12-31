package sqlite

import (
	"time"

	"checkmate/internal/app"
	"checkmate/internal/domain"
)

func (t tx) SaveSubscription(s app.Session, p domain.Subscription) error {
	// Replaces the earlier one of the session and that of anyone who used this browser before.
	return t.exec(`INSERT OR REPLACE INTO push_subscriptions (user_id, session_id, expires_at, endpoint, public_key, auth, locale) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		s.UserID, s.ID, s.ExpiresAt.Unix(), p.Endpoint, p.PublicKey, p.Auth, p.Locale)
}

func (t tx) Subscriptions(userID int64, now time.Time) ([]domain.Subscription, error) {
	return list(t, func(p *domain.Subscription) []any {
		return []any{&p.ID, &p.SessionID, &p.Endpoint, &p.PublicKey, &p.Auth, &p.Locale}
	}, `SELECT id, session_id, endpoint, public_key, auth, locale FROM push_subscriptions WHERE user_id = ? AND expires_at > ? ORDER BY id DESC`,
		userID, now.Unix())
}

func (t tx) DeleteSubscription(id int64) error {
	return t.exec(`DELETE FROM push_subscriptions WHERE id = ?`, id)
}

func (t tx) DeleteSubscriptionOf(sessionID string) error {
	return t.exec(`DELETE FROM push_subscriptions WHERE session_id = ?`, sessionID)
}
