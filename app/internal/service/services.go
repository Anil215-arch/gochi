package service

import (
	"github.com/sriniously/referral-system/internal/lib/job"
	"github.com/sriniously/referral-system/internal/repository"
	"github.com/sriniously/referral-system/internal/server"
)

type Services struct {
	Auth *AuthService
	Job  *job.JobService
}

func NewServices(s *server.Server, repos *repository.Repositories) (*Services, error) {
	authService := NewAuthService(s)

	return &Services{
		Job:  s.Job,
		Auth: authService,
	}, nil
}
