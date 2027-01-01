package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"checkmate/internal/domain"
)

const heartbeat = 25 * time.Second // proxies close connections that stay silent for longer

// streamEvents tells a page about changes with server-sent events, until it closes or the session ends.
func streamEvents(c *request) (any, error) {
	game, _ := strconv.ParseInt(c.r.URL.Query().Get("game"), 10, 64) // 0 for none
	stream := c.app.OpenStream(c.actor, game)
	defer c.app.CloseStream(c.actor, stream)

	h := c.w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Accel-Buffering", "no") // nginx would hold everything back
	control := http.NewResponseController(c.w)
	send := func(text string) bool {
		_ = control.SetWriteDeadline(time.Now().Add(2 * heartbeat)) // not every writer supports it
		_, err := fmt.Fprint(c.w, text)
		return err == nil && control.Flush() == nil
	}
	if !send(": hello\n\n") {
		return written{}, nil
	}
	ticker := time.NewTicker(heartbeat)
	defer ticker.Stop()
	for {
		select {
		case e, open := <-stream.Events:
			if !open {
				return written{}, nil // the page connects again and loads everything
			}
			data, err := json.Marshal(e)
			if err != nil || !send("data: "+string(data)+"\n\n") {
				return written{}, nil // cannot fail, and there is no way to answer any more
			}
		case <-ticker.C:
			if _, err := c.app.Authenticate(c.r.Context(), c.session); err != nil || !send(": still here\n\n") {
				return written{}, nil // logged out in the meantime
			}
		case <-c.r.Context().Done():
			return written{}, nil
		case <-c.app.Stopping():
			return written{}, nil
		}
	}
}

func getStatus(c *request) (any, error) {
	mode, err := c.app.RegistrationMode(c.r.Context())
	result := map[string]any{"registration": mode, "user": nil, "engine": c.app.HasEngine(), "version": c.config.Version}
	if c.user.ID != 0 {
		result["user"] = c.toUser(c.user)
	}
	return result, err
}

func setMuted(c *request) (any, error) {
	in, err := decode[struct{ Kinds []string }](c)
	if err != nil {
		return nil, err
	}
	return c.changedUser(c.app.SetMuted(c.r.Context(), c.actor, in.Kinds))
}

func setOnboarding(c *request) (any, error) {
	in, err := decode[struct{ Step *string }](c)
	if err != nil {
		return nil, err
	}
	if in.Step == nil { // must not end the introduction by accident
		return nil, domain.ErrInvalid
	}
	return c.changedUser(c.app.SetOnboarding(c.r.Context(), c.actor, *in.Step))
}

func (c *request) changedUser(u domain.User, err error) (any, error) { return c.toUser(u), err }

func enableNtfy(c *request) (any, error) {
	in, err := decode[struct{ Locale string }](c)
	if err != nil {
		return nil, err
	}
	return c.changedUser(c.app.EnableNtfy(c.r.Context(), c.actor, in.Locale))
}

func disableNtfy(c *request) (any, error) {
	return c.changedUser(c.app.DisableNtfy(c.r.Context(), c.actor))
}

func testNtfy(c *request) (any, error) { return nil, c.app.TestNtfy(c.r.Context(), c.actor) }
