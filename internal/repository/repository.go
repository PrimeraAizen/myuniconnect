package repository

import postgres "github.com/PrimeraAizen/myuniconnect/pkg/adapter"

type Repository struct {
	Example Example
	Health  Health
	User    UserRepository
}

func NewRepositories(pg *postgres.Postgres) *Repository {
	return &Repository{
		Example: NewExampleRepository(pg),
		Health:  NewHealthRepository(pg),
		User:    NewUserRepository(pg),
	}
}
