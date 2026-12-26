package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"saffronreal.estate/backend/internal/model"
)

var (
	ErrUserNotFound  = errors.New("user not found")
	ErrEmailConflict = errors.New("email is already in use")
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(
	pool *pgxpool.Pool,
) *UserRepository {
	return &UserRepository{
		pool: pool,
	}
}

func (r *UserRepository) GetOrCreateUser(ctx context.Context, email string) (model.User, error) {
	const query = `
		WITH inserted AS (
			INSERT INTO users(email) VALUES ($1)
			ON CONFLICT (email) DO NOTHING
			RETURNING *
		)
		SELECT * FROM inserted
		UNION ALL
		SELECT * FROM users WHERE email = $1
		LIMIT 1;
	`

	rows, err := r.pool.Query(ctx, query, email)
	if err != nil {
		return model.User{}, err
	}

	user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.User])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrEmailConflict
	}
	return user, err
}

func (r *UserRepository) GetUser(ctx context.Context, email string) (model.User, error) {
	const query = `
		SELECT * FROM users WHERE email = $1
	`

	rows, err := r.pool.Query(ctx, query, email)
	if err != nil {
		return model.User{}, err
	}

	user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.User])
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrUserNotFound
	}
	return user, err
}
