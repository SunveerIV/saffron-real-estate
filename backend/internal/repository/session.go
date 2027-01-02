package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"saffronreal.estate/backend/internal/model"
)

var ErrInvalidMagicLink = errors.New("invalid or expired magic link")

type SessionRepository struct {
	pool *pgxpool.Pool
}

func NewSessionRepository(pool *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{
		pool: pool,
	}
}

// CreateFromMagicLink consumes the link and inserts the session atomically.
func (r *SessionRepository) CreateFromMagicLink(
	ctx context.Context,
	linkHash, sessionHash [32]byte,
	lifetime time.Duration,
) (model.Session, error) {
	const query = `
		WITH consumed AS (
			DELETE FROM magic_link_tokens
			WHERE token_hash = $1 AND expires_at > NOW()
			RETURNING user_id
		)
		INSERT INTO sessions (user_id, token_hash, expires_at)
		SELECT user_id, $2, NOW() + $3::interval FROM consumed
		RETURNING *
	`

	rows, err := r.pool.Query(ctx, query, linkHash[:], sessionHash[:], lifetime)
	if err != nil {
		return model.Session{}, err
	}
	session, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.Session])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Session{}, ErrInvalidMagicLink
	}
	return session, err
}
