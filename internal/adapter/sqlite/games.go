package sqlite

import (
	"encoding/json"
	"strings"

	"checkmate/internal/domain"
)

const selectGame = `SELECT id, coalesce(white_id, 0), coalesce(black_id, 0), engine_elo, initial, increment, rated, trainer, moves, white_ms, black_ms, turn_at,
	offer, white_offer, black_offer, result, reason, white_rating, black_rating, white_change, black_change, created_at, ended_at, analysed, start FROM games `

// moveList stores moves separated by spaces.
type moveList []string

func (m *moveList) Scan(value any) error {
	text, _ := value.(string)
	*m = strings.Fields(text)
	return nil
}

func gameFields(g *domain.Game) []any {
	return []any{
		&g.ID, &g.White, &g.Black, &g.EngineElo, &g.Control.Initial, &g.Control.Increment, &g.Rated, &g.Trainer, (*moveList)(&g.Moves), &g.WhiteMS, &g.BlackMS, &g.TurnAt,
		&g.Offer, &g.WhiteOffer, &g.BlackOffer, &g.Result, &g.Reason, &g.WhiteRating, &g.BlackRating, &g.WhiteChange, &g.BlackChange, &g.CreatedAt, &g.EndedAt, &g.Analysed, &g.Start,
	}
}

func (t tx) Game(id int64) (domain.Game, error) {
	return get(t, gameFields, selectGame+`WHERE id = ?`, id)
}

func (t tx) AddGame(g domain.Game) (int64, error) {
	return t.insert(`INSERT INTO games (white_id, black_id, engine_elo, initial, increment, rated, trainer, white_ms, black_ms, turn_at, white_offer, black_offer, white_rating, black_rating, created_at, start)
		VALUES (nullif(?, 0), nullif(?, 0), ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		g.White, g.Black, g.EngineElo, g.Control.Initial, g.Control.Increment, g.Rated, g.Trainer, g.WhiteMS, g.BlackMS, g.TurnAt, g.WhiteOffer, g.BlackOffer, g.WhiteRating, g.BlackRating, g.CreatedAt, g.Start)
}

func (t tx) UpdateGame(g domain.Game) error {
	return t.exec(`UPDATE games SET moves = ?, plies = ?, white_ms = ?, black_ms = ?, turn_at = ?, offer = ?, white_offer = ?, black_offer = ?, result = ?, reason = ?,
		white_rating = ?, black_rating = ?, white_change = ?, black_change = ?, ended_at = ? WHERE id = ?`,
		strings.Join(g.Moves, " "), len(g.Moves), g.WhiteMS, g.BlackMS, g.TurnAt, string(g.Offer), g.WhiteOffer, g.BlackOffer, string(g.Result), string(g.Reason),
		g.WhiteRating, g.BlackRating, g.WhiteChange, g.BlackChange, g.EndedAt, g.ID)
}

func (t tx) RunningGames(userID int64) ([]domain.Game, error) {
	return list(t, gameFields, selectGame+`WHERE result = '' AND (white_id = ?1 OR black_id = ?1) ORDER BY turn_at DESC`, userID)
}

func (t tx) AllRunningGames() ([]domain.Game, error) {
	return list(t, gameFields, selectGame+`WHERE result = '' ORDER BY id`)
}

func (t tx) FinishedGames(userID int64, limit, offset int) ([]domain.Game, error) {
	return list(t, gameFields, selectGame+`WHERE (result NOT IN ('', '*') OR reason = 'imported') AND (white_id = ?1 OR black_id = ?1) ORDER BY ended_at DESC, id DESC LIMIT ?2 OFFSET ?3`,
		userID, limit, offset)
}

func (t tx) HasTimedGame(userID int64) (bool, error) {
	return get(t, column[bool], `SELECT EXISTS (SELECT 1 FROM games WHERE result = '' AND initial > 0 AND (white_id = ?1 OR black_id = ?1))`, userID)
}

func (t tx) Record(userID int64) (domain.Record, error) {
	return get(t, func(r *domain.Record) []any { return []any{&r.Won, &r.Drawn, &r.Lost} },
		`SELECT count(*) FILTER (WHERE result = CASE WHEN white_id = ?1 THEN '1-0' ELSE '0-1' END),
			count(*) FILTER (WHERE result = '1/2-1/2'),
			count(*) FILTER (WHERE result = CASE WHEN white_id = ?1 THEN '0-1' ELSE '1-0' END)
		FROM games WHERE white_id = ?1 OR black_id = ?1`, userID)
}

func (t tx) RatingHistory(userID int64) ([]domain.RatingPoint, error) {
	return list(t, func(p *domain.RatingPoint) []any { return []any{&p.At, &p.Rating} },
		`SELECT ended_at, CASE WHEN white_id = ?1 THEN white_rating + white_change ELSE black_rating + black_change END
		FROM games WHERE rated AND result NOT IN ('', '*') AND (white_id = ?1 OR black_id = ?1) ORDER BY ended_at, id`, userID)
}

// NextToAnalyse prefers games in which someone is waiting for it.
func (t tx) NextToAnalyse(except []int64) (domain.Game, error) {
	ids, err := json.Marshal(append([]int64{}, except...)) // never null, which nothing is NOT IN
	if err != nil {
		return domain.Game{}, err
	}
	return get(t, gameFields, selectGame+`WHERE analysed <= plies AND (result != '*' OR reason = 'imported') AND id NOT IN (SELECT value FROM json_each(?))
		ORDER BY trainer AND result = '' DESC, reason = 'imported', result = '', id LIMIT 1`, string(ids))
}

func (t tx) WaitingImports(userID int64) (int, error) {
	return get(t, column[int], `SELECT count(*) FROM games WHERE analysed <= plies AND reason = 'imported' AND white_id = ?`, userID)
}

func (t tx) AddEvaluation(gameID int64, ply int, e domain.Evaluation) error {
	if err := t.exec(`INSERT INTO evaluations (game_id, ply, cp, mate, best, lead) VALUES (?, ?, ?, ?, ?, ?)`, gameID, ply, e.CP, e.Mate, e.Best, e.Lead); err != nil {
		return err
	}
	return t.exec(`UPDATE games SET analysed = ? WHERE id = ?`, ply+1, gameID)
}

func (t tx) DropEvaluations(gameID int64, from int) error {
	if err := t.exec(`DELETE FROM evaluations WHERE game_id = ? AND ply >= ?`, gameID, from); err != nil {
		return err
	}
	return t.exec(`UPDATE games SET analysed = min(analysed, ?) WHERE id = ?`, from, gameID)
}

func (t tx) Evaluations(gameID int64) ([]domain.Evaluation, error) {
	return list(t, func(e *domain.Evaluation) []any { return []any{&e.CP, &e.Mate, &e.Best, &e.Lead} },
		`SELECT cp, mate, best, lead FROM evaluations WHERE game_id = ? ORDER BY ply`, gameID)
}

func (t tx) Messages(gameID int64) ([]domain.Message, error) {
	return list(t, func(m *domain.Message) []any { return []any{&m.ID, &m.UserID, &m.Ply, &m.Text, &m.CreatedAt} },
		`SELECT id, user_id, ply, text, created_at FROM messages WHERE game_id = ? ORDER BY id`, gameID)
}

func (t tx) AddMessage(gameID int64, m domain.Message) error {
	return t.exec(`INSERT INTO messages (game_id, user_id, ply, text, created_at) VALUES (?, ?, ?, ?, ?)`, gameID, m.UserID, m.Ply, m.Text, m.CreatedAt)
}
