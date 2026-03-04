package service

import (
	"geni-core/internal/db/sqlc"
	"geni-core/internal/service/auth"
	"geni-core/internal/utils/secure"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Services struct {
	Auth *auth.Service
}

func New(db *pgxpool.Pool, tokenService *secure.TokenService) *Services {
	queries := sqlc.New(db)

	return &Services{
		Auth: auth.New(queries, tokenService),
	}
}
