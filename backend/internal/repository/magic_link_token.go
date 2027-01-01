package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"saffronreal.estate/backend/internal/model"
)

var (
	ErrInvalidUserId = errors.New("invalid user id")
)

type MagicLinkTokenRepository struct {
	pool *pgxpool.Pool
}

func NewMagicLinkTokenRepository(pool *pgxpool.Pool) *MagicLinkTokenRepository {
	return &MagicLinkTokenRepository{
		pool: pool,
	}
}

func (r *MagicLinkTokenRepository) New(ctx context.Context, userUuid pgtype.UUID, tokenHash [32]byte) (*model.MagicLinkToken, error) {
	if !userUuid.Valid {
		return nil, ErrInvalidUserId
	}

	const query = `
		INSERT INTO magic_link_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, NOW() + INTERVAL '15 minutes')
		RETURNING *
	`

	rows, err := r.pool.Query(ctx, query, userUuid, tokenHash[:])
	if err != nil {
		return nil, err
	}

	token, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.MagicLinkToken])

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return nil, ErrInvalidUserId
		}
		return nil, err
	}
	return &token, nil
}
