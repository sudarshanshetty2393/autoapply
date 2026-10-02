package repository

import (
	"gorm.io/gorm"
)

type Repository struct {
	HealthRepository HealthRepository
}

func NewRepository(db *gorm.DB) Repository {
	return Repository{
		HealthRepository: NewHealthRepository(db),
	}
}
