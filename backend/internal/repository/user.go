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

func (r *UserRepository) NewUser(ctx context.Context, email string) (model.User, error) {
	const query = `
		INSERT INTO users(email) VALUES ($1)
		ON CONFLICT (email) DO NOTHING
		RETURNING *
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
	emailExists, err := r.EmailExists(ctx, email)
	if err != nil {
		return model.User{}, err
	}

	if !emailExists {
		return model.User{}, ErrUserNotFound
	}

	return r.userFromEmail(ctx, email)
}

func (r *UserRepository) userFromEmail(ctx context.Context, email string) (model.User, error) {
	const userFromEmailQuery = `
		SELECT * FROM users WHERE email = $1 LIMIT 1
	`

	rows, err := r.pool.Query(ctx, userFromEmailQuery, email)
	if err != nil {
		return model.User{}, err
	}

	return pgx.CollectOneRow(rows, pgx.RowToStructByName[model.User])
}

func (r *UserRepository) EmailExists(ctx context.Context, email string) (bool, error) {
	const userExistsQuery = `
		SELECT EXISTS (
			SELECT * FROM users WHERE email = $1
		);
	`
	var emailExists bool
	err := r.pool.QueryRow(ctx, userExistsQuery, email).Scan(&emailExists)
	if err != nil {
		return false, err
	}

	return emailExists, nil
}
