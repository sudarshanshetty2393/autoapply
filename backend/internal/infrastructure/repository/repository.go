package repository

import (
	"gorm.io/gorm"
)

type Repository struct {
	Transactor        Transactor
	HealthRepository  HealthRepository
	UserRepository    UserRepository
	InviteRepository  InviteRepository
	SessionRepository SessionRepository
}

func NewRepository(db *gorm.DB) Repository {
	return Repository{
		Transactor:        NewTransactor(db),
		HealthRepository:  NewHealthRepository(db),
		UserRepository:    NewUserRepository(db),
		InviteRepository:  NewInviteRepository(db),
		SessionRepository: NewSessionRepository(db),
	}
}
