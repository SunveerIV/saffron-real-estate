package model

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type MagicLinkToken struct {
	Id        pgtype.UUID `json:"id" db:"id"`
	UserId    pgtype.UUID `json:"user_id" db:"user_id"`
	TokenHash []byte      `json:"token_hash" db:"token_hash"`
	CreatedAt time.Time   `json:"created_at" db:"created_at"`
	ExpiresAt time.Time   `json:"expires_at" db:"expires_at"`
}
