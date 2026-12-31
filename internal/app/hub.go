package app

import "sync"

// Event tells an open page that something changed. The page then loads it, so a lost event does no
// harm as long as the page loads everything again after a lost connection.
type Event struct {
	Kind string `json:"kind"` // "lobby", "game" or "started"
	Game int64  `json:"game,omitempty"`
}

// Stream belongs to one open page.
type Stream struct {
	Events chan Event // closed when the page reads too slowly
	game   int64      // that the page shows, or 0
}

const maxStreams = 50 // per user

// hub knows the open pages of all users. The zero value is ready to use.
// shortcut: in memory, needs a message broker if the app ever runs on several servers
type hub struct {
	mu      sync.Mutex
	streams map[int64]map[*Stream]struct{}
}

func (h *hub) open(userID, game int64) *Stream {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.streams == nil {
		h.streams = map[int64]map[*Stream]struct{}{}
	}
	if h.streams[userID] == nil {
		h.streams[userID] = map[*Stream]struct{}{}
	}
	for old := range h.streams[userID] {
		if len(h.streams[userID]) < maxStreams {
			break
		}
		h.drop(userID, old)
	}
	s := &Stream{make(chan Event, 32), game}
	h.streams[userID][s] = struct{}{}
	return s
}

func (h *hub) drop(userID int64, s *Stream) {
	if _, open := h.streams[userID][s]; !open {
		return
	}
	close(s.Events)
	delete(h.streams[userID], s)
	if len(h.streams[userID]) == 0 {
		delete(h.streams, userID)
	}
}

func (h *hub) close(userID int64, s *Stream) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.drop(userID, s)
}

func (h *hub) send(userID int64, e Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for s := range h.streams[userID] {
		select {
		case s.Events <- e:
		default:
			h.drop(userID, s)
		}
	}
}

// watching reports whether a user has a game on the screen.
func (h *hub) watching(userID, game int64) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	for s := range h.streams[userID] {
		if s.game == game {
			return true
		}
	}
	return false
}

// OpenStream reports changes to a page until CloseStream. The game is the one that the page shows, or 0.
func (a *App) OpenStream(actor Actor, game int64) *Stream { return a.hub.open(actor.UserID, game) }

func (a *App) CloseStream(actor Actor, s *Stream) { a.hub.close(actor.UserID, s) }

// Stopping ends when the server stops.
func (a *App) Stopping() <-chan struct{} { return a.life.Done() }

func (a *App) lobbyChanged(userIDs ...int64) {
	for _, id := range userIDs {
		a.hub.send(id, Event{Kind: "lobby"})
	}
}
