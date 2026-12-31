// Package ntfy implements app.Ntfy for ntfy.sh or an own server.
package ntfy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"checkmate/internal/app"
	"checkmate/internal/domain"
)

type Client struct {
	Server string // such as https://ntfy.sh
	Token  string // access token, empty for none
	App    string // address of this app for a tap on a notification, empty for none
}

var _ app.Ntfy = Client{}

func (c Client) URL(topic string) string { return strings.TrimRight(c.Server, "/") + "/" + topic }

var client = &http.Client{Timeout: 10 * time.Second}

func (c Client) Send(ctx context.Context, topic string, m app.Message, locale string) error {
	title, text := words(m, locale)
	message := map[string]any{"topic": topic, "title": title, "message": text, "tags": []string{"chess_pawn"}}
	if c.App != "" {
		message["click"] = strings.TrimRight(c.App, "/") + m.Path
	}
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Server, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		request.Header.Set("Authorization", "Bearer "+c.Token)
	}
	response, err := client.Do(request)
	if err != nil {
		if withURL := (*url.Error)(nil); errors.As(err, &withURL) {
			err = withURL.Err
		}
		return err
	}
	_ = response.Body.Close() // nothing in it matters
	if response.StatusCode/100 != 2 {
		return fmt.Errorf("the server answered %s", response.Status)
	}
	return nil
}

// words mirrors web/sw/push.ts, which does the same for the browser.
func words(m app.Message, locale string) (title, text string) {
	german := locale == "de"
	pick := func(en, de string) string {
		if german {
			return de
		}
		return en
	}
	switch m.Kind {
	case domain.NoteChallenge:
		return pick("New challenge", "Neue Herausforderung"), fmt.Sprintf(pick("%s wants to play.", "%s möchte spielen."), m.Name)
	case domain.NoteAccepted:
		return pick("The game begins", "Die Partie beginnt"), fmt.Sprintf(pick("%s accepted your challenge.", "%s hat deine Herausforderung angenommen."), m.Name)
	case domain.NoteTurn:
		return pick("Your move", "Du bist am Zug"), fmt.Sprintf(pick("%s has moved.", "%s hat gezogen."), m.Name)
	case domain.NoteDraw:
		return pick("Draw offer", "Remisangebot"), fmt.Sprintf(pick("%s offers a draw.", "%s bietet Remis an."), m.Name)
	case domain.NoteChat:
		return pick("New message", "Neue Nachricht"), fmt.Sprintf(pick("%s wrote in your game.", "%s hat in eurer Partie geschrieben."), m.Name)
	case domain.NoteFriend:
		return pick("Friend request", "Freundschaftsanfrage"), fmt.Sprintf(pick("%s wants to be your friend.", "%s möchte mit dir befreundet sein."), m.Name)
	case domain.NoteEnd:
		title = map[string]string{
			"won": pick("You won", "Du hast gewonnen"), "lost": pick("You lost", "Du hast verloren"),
			"drawn": pick("Draw", "Remis"), "aborted": pick("Game aborted", "Partie abgebrochen"),
		}[m.Result]
		return title, fmt.Sprintf(pick("Your game against %s is over.", "Deine Partie gegen %s ist zu Ende."), m.Name)
	}
	return "checkmate", pick("Notifications work.", "Benachrichtigungen funktionieren.")
}
