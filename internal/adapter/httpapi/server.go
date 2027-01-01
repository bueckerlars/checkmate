// Package httpapi exposes the use cases as a JSON API. It translates between
// HTTP and the core and holds no rules of its own.
package httpapi

import (
	"net/http"

	"checkmate/internal/app"
)

type Server struct {
	app    *app.App
	secret []byte // signs session tokens
	config Config
}

// New returns the complete web app. Everything outside /api/ goes to frontend.
func New(a *app.App, secret []byte, config Config, frontend http.Handler) http.Handler {
	s := &Server{a, secret, config}
	mux := http.NewServeMux()
	public := func(pattern string, h handler) { mux.HandleFunc(pattern, s.serve(withSession(h))) }
	authed := func(pattern string, h handler) { public(pattern, requireUser(h)) }

	public("GET /api/status", getStatus)
	public("POST /api/register", register)
	public("POST /api/login", login)
	public("POST /api/login/passkey", startPasskeyLogin)
	public("POST /api/login/passkey/{request}", finishPasskeyLogin)
	public("POST /api/logout", logout)
	public("POST /api/reset", resetPassword)

	authed("PUT /api/me/password", changePassword)
	authed("DELETE /api/me", deleteMe)
	authed("GET /api/me/passkeys", listPasskeys)
	authed("POST /api/me/passkeys", startPasskeyRegistration)
	authed("POST /api/me/passkeys/{request}", finishPasskeyRegistration)
	authed("DELETE /api/me/passkeys/{id}", deletePasskey)
	authed("GET /api/me/sessions", listDevices)
	authed("DELETE /api/me/sessions", logoutOthers)
	authed("DELETE /api/me/sessions/{id}", logoutDevice)
	authed("PUT /api/me/onboarding", setOnboarding)
	authed("PUT /api/me/muted", setMuted)
	authed("GET /api/me/push", getPushKey)
	authed("PUT /api/me/push", subscribe)
	authed("DELETE /api/me/push", unsubscribe)
	authed("POST /api/me/push/test", testPush)
	authed("PUT /api/me/ntfy", enableNtfy)
	authed("DELETE /api/me/ntfy", disableNtfy)
	authed("POST /api/me/ntfy/test", testNtfy)

	// The core checks the role.
	authed("GET /api/invites", listInvites)
	authed("POST /api/invites", createInvite)
	authed("DELETE /api/invites/{id}", deleteInvite)
	authed("GET /api/admin", getAdmin)
	authed("PUT /api/admin/registration", setRegistration)
	authed("PUT /api/admin/invites", setInviteRules)
	authed("POST /api/admin/users/{id}/reset", createReset)
	authed("PUT /api/admin/users/{id}/role", setRole)
	authed("PUT /api/admin/users/{id}/blocked", setBlocked)
	authed("DELETE /api/admin/users/{id}", deleteUser)

	authed("GET /api/events", streamEvents)
	authed("GET /api/lobby", getLobby)
	authed("GET /api/users/{id}", getProfile)
	authed("POST /api/friends", addFriend)
	authed("POST /api/friends/{id}/accept", acceptFriend)
	authed("DELETE /api/friends/{id}", removeFriend)
	authed("POST /api/challenges", createChallenge)
	authed("POST /api/challenges/{id}/accept", acceptChallenge)
	authed("DELETE /api/challenges/{id}", deleteChallenge)

	authed("GET /api/games", listGames)
	authed("POST /api/games", playEngine)
	authed("POST /api/games/import", importGame)
	authed("GET /api/games/{id}", getGame)
	authed("POST /api/games/{id}/moves", move)
	authed("POST /api/games/{id}/resign", gameAction((*app.App).Resign))
	authed("POST /api/games/{id}/abort", gameAction((*app.App).Abort))
	authed("POST /api/games/{id}/takeback", gameAction((*app.App).TakeBack))
	authed("POST /api/games/{id}/claim", gameAction((*app.App).Claim))
	authed("POST /api/games/{id}/draw", gameAction((*app.App).OfferDraw))
	authed("DELETE /api/games/{id}/draw", gameAction((*app.App).DeclineDraw))
	authed("POST /api/games/{id}/rematch", rematch)
	authed("POST /api/games/{id}/messages", say)
	authed("GET /api/games/{id}/analysis", getAnalysis)
	authed("GET /api/games/{id}/line", getLine)
	authed("GET /api/games/{id}/hint", getHint)
	authed("GET /api/games/{id}/pgn", getPGN)

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, r, http.StatusNotFound, map[string]string{"error": "not_found"})
	})
	mux.Handle("/", frontend)

	return secureHeaders(http.NewCrossOriginProtection().Handler(mux))
}

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}
