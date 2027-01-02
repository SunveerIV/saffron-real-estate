package model

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type Session struct {
	Id        pgtype.UUID `json:"id" db:"id"`
	UserId    pgtype.UUID `json:"user_id" db:"user_id"`
	TokenHash []byte      `json:"-" db:"token_hash"`
	ExpiresAt time.Time   `json:"expires_at" db:"expires_at"`
	CreatedAt time.Time   `json:"created_at" db:"created_at"`
}
