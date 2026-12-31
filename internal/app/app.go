package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"runtime"
	"sync"
	"time"

	"checkmate/internal/domain"
)

// App offers all use cases to the driving adapters.
type App struct {
	store     Store
	hasher    Hasher
	verifier  PasskeyVerifier
	push      Push
	ntfy      Ntfy
	opponent  Engine // plays; nil without Stockfish
	analyst   Engine // evaluates in the background
	now       func() time.Time
	hurry     bool
	limiter   limiter
	hashing   slots // password hashing must leave processors for everything else
	pushes    slots // notifications on their way
	dummyHash string

	registrations pending[registration]
	logins        pending[FinishLogin]

	hub     hub
	timers  timers
	analyse chan struct{} // wakes the analysis

	life     context.Context // ends when the server stops
	stop     context.CancelFunc
	starting sync.Mutex     // so that nothing starts while Stop waits
	work     sync.WaitGroup // everything that runs in the background
}

// Adapters are the technologies behind the ports.
type Adapters struct {
	Store    Store
	Hasher   Hasher
	Verifier PasskeyVerifier
	Push     Push
	Ntfy     Ntfy
	Opponent Engine
	Analyst  Engine
	Now      func() time.Time
	Hurry    bool // the engine answers without a pause, for tests
}

func New(d Adapters) (*App, error) {
	dummyHash, err := d.Hasher.Hash("dummy password")
	life, stop := context.WithCancel(context.Background())
	return &App{
		store: d.Store, hasher: d.Hasher, verifier: d.Verifier, push: d.Push, ntfy: d.Ntfy, opponent: d.Opponent, analyst: d.Analyst, now: d.Now, hurry: d.Hurry,
		dummyHash: dummyHash, hashing: make(slots, max(1, runtime.GOMAXPROCS(0)/2)), pushes: make(slots, 20),
		analyse: make(chan struct{}, 1), life: life, stop: stop,
	}, err
}

// Start continues running games and evaluates positions in the background until Stop.
func (a *App) Start(ctx context.Context) error {
	if err := a.resumeGames(ctx); err != nil {
		return err
	}
	if a.analyst != nil {
		a.background(a.watchAnalysis)
	}
	return nil
}

// Stop ends all open streams and waits for everything in the background.
func (a *App) Stop() {
	a.starting.Lock()
	a.stop()
	a.starting.Unlock()
	a.timers.clear()
	a.work.Wait()
}

func (a *App) background(work func()) {
	a.starting.Lock()
	defer a.starting.Unlock()
	if a.life.Err() == nil {
		a.work.Go(work)
	}
}

// HasEngine reports whether Stockfish is there.
func (a *App) HasEngine() bool { return a.opponent != nil }

// Actor is the signed-in user of a use case.
type Actor struct {
	UserID int64
}

// run executes a use case without a result in a transaction.
func (a *App) run(ctx context.Context, work func(Tx) error) error { return a.store.InTx(ctx, work) }

// query executes a use case with a result in a transaction.
func query[T any](ctx context.Context, a *App, work func(Tx) (T, error)) (result T, err error) {
	err = a.store.InTx(ctx, func(tx Tx) error {
		result, err = work(tx)
		return err
	})
	return
}

// view executes a use case that only reads.
func view[T any](ctx context.Context, a *App, work func(Tx) (T, error)) (result T, err error) {
	err = a.store.InReadTx(ctx, func(tx Tx) error {
		result, err = work(tx)
		return err
	})
	return
}

func requireAdmin(tx Tx, actor Actor) error {
	u, err := tx.User(actor.UserID)
	if err == nil && u.Role != domain.RoleAdmin {
		err = domain.ErrForbidden
	}
	return err
}

// newToken returns a random token and the hash to store. Random tokens need no slow hash.
func newToken() (token, hash string) {
	token = rand.Text()
	return token, hashToken(token)
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
