package service

import (
	"github.com/PrimeraAizen/myuniconnect/config"
	"github.com/PrimeraAizen/myuniconnect/internal/repository"
)

type Service struct {
	ExampleService Example
	HealthService  Health
	AuthService    AuthService
}

type Deps struct {
	Repos  *repository.Repository
	Config *config.Config
}

func NewServices(deps Deps) *Service {
	authService, err := NewAuthService(deps.Repos.User, deps.Config)
	if err != nil {
		panic("failed to create auth service: " + err.Error())
	}

	return &Service{
		ExampleService: NewExampleService(deps.Repos.Example),
		HealthService:  NewHealthService(deps.Repos.Health),
		AuthService:    authService,
	}
}
