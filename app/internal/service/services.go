package service

import (
	"github.com/sriniously/referral-system/internal/repository"
	"github.com/sriniously/referral-system/internal/server"
)

type Services struct {
	Auth *AuthService
}

func NewServices(s *server.Server, repos *repository.Repositories) (*Services, error) {
	authService := NewAuthService(s)

	return &Services{
		Auth: authService,
	}, nil
}
