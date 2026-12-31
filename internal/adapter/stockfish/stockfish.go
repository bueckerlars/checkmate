// Package stockfish implements app.Engine with a Stockfish process that speaks UCI.
package stockfish

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"checkmate/internal/app"
	"checkmate/internal/domain"
)

const (
	hashMB   = 32
	patience = 15 * time.Second // beyond the thinking time, also covers the start
	idleTime = 5 * time.Minute  // without a question until the process ends and frees its memory
)

// Engine starts Stockfish when it is needed. It uses a single thread.
type Engine struct {
	path string
	nice int // how much it lets other processes go first, 0 to 19

	mu      sync.Mutex
	process *process
	idle    *time.Timer
}

var _ app.Engine = (*Engine)(nil)

func New(path string, nice int) *Engine { return &Engine{path: path, nice: nice} }

type process struct {
	cmd *exec.Cmd
	in  io.WriteCloser
	out *bufio.Scanner
}

// Search answers one question after the other.
func (e *Engine) Search(ctx context.Context, start string, moves []string, elo int, think time.Duration) (domain.Evaluation, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return domain.Evaluation{}, err
	}
	if e.idle != nil {
		e.idle.Stop()
	}
	if e.process == nil {
		p, err := e.start()
		if err != nil {
			return domain.Evaluation{}, err
		}
		e.process = p
	}
	p := e.process
	ctx, cancel := context.WithTimeout(ctx, think+patience)
	defer cancel()
	stop := context.AfterFunc(ctx, func() { _ = p.cmd.Process.Kill() }) // ends the reading below
	result, err := p.search(start, moves, elo, think)
	if !stop() || err != nil {
		e.quit()
		return domain.Evaluation{}, errors.Join(ctx.Err(), err)
	}
	e.idle = time.AfterFunc(idleTime, e.Close)
	return result, nil
}

// Close ends the process. The next question starts a new one.
func (e *Engine) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.quit()
}

func (e *Engine) quit() {
	if e.process == nil {
		return
	}
	_ = e.process.in.Close()
	_ = e.process.cmd.Process.Kill() // it has nothing to save
	_ = e.process.cmd.Wait()
	e.process = nil
}

func (e *Engine) start() (*process, error) {
	cmd := exec.Command(e.path)
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	// Threads that start later inherit this, and those that search start on demand.
	if err := syscall.Setpriority(syscall.PRIO_PROCESS, cmd.Process.Pid, e.nice); err != nil {
		slog.Warn("cannot lower the priority of Stockfish", "error", err)
	}
	return &process{cmd, in, bufio.NewScanner(out)}, nil
}

func (p *process) search(start string, moves []string, elo int, think time.Duration) (e domain.Evaluation, err error) {
	limit := "false"
	var second domain.Evaluation
	if elo > 0 {
		limit = fmt.Sprintf("true\nsetoption name UCI_Elo value %d", elo)
	}
	position := "position startpos"
	if start != "" {
		position = "position fen " + start
	}
	if len(moves) > 0 {
		position += " moves " + strings.Join(moves, " ")
	}
	// Two lines tell whether the best move is the only good one. With an Elo, Stockfish looks at four anyway.
	if _, err = fmt.Fprintf(p.in, "setoption name Hash value %d\nsetoption name MultiPV value 2\nsetoption name UCI_LimitStrength value %s\n%s\ngo movetime %d\n",
		hashMB, limit, position, max(think.Milliseconds(), 1)); err != nil {
		return
	}
	for p.out.Scan() {
		words := strings.Fields(p.out.Text())
		if len(words) == 0 {
			continue
		}
		switch words[0] {
		case "info":
			if i := slices.Index(words, "multipv"); i > 0 && i+1 < len(words) && words[i+1] == "2" {
				readScore(words, &second)
				// With an Elo, Stockfish may end with a worse move on the first line. The lead from before that counts.
				if lead := e.WinChance() - second.WinChance(); lead >= 0 {
					e.Lead = lead
				}
			} else {
				readScore(words, &e)
				if i := slices.Index(words, "pv"); i > 0 && !slices.Contains(words, "lowerbound") && !slices.Contains(words, "upperbound") {
					e.Line = strings.Join(words[i+1:], " ")
				}
			}
		case "bestmove":
			if len(words) > 1 && words[1] != "(none)" {
				e.Best = words[1]
			}
			return e, nil
		}
	}
	return e, errors.Join(errors.New("stockfish ended"), p.out.Err())
}

// readScore takes over the score of a line such as "info depth 9 score cp 31 nodes 4000 pv e2e4".
func readScore(words []string, e *domain.Evaluation) {
	for i := 1; i+2 < len(words); i++ {
		if words[i] != "score" {
			continue
		}
		value, err := strconv.Atoi(words[i+2])
		if err != nil {
			return
		}
		e.CP, e.Mate = 0, 0
		if words[i+1] == "mate" {
			e.Mate = value
		} else {
			e.CP = value
		}
		return
	}
}
