package handlers

import (
	"geni-core/internal/http/handlers/auth"
	"geni-core/internal/service"
)

type Handlers struct {
	Auth *auth.Handler
}

func New(services *service.Services) *Handlers {
	return &Handlers{
		Auth: auth.New(services.Auth),
	}
}
