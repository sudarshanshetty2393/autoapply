package entity

import (
	"strings"
	"time"

	"github.com/google/uuid"
	gonanoid "github.com/matoous/go-nanoid/v2"
	"gorm.io/gorm"
)

const (
	alphabets = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	idLength  = 12
)

type BaseModel struct {
	ID        string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt
}

func (base *BaseModel) BeforeCreate(tx *gorm.DB) error {
	if base.ID == "" {
		base.ID = NewID()
	}
	base.CreatedAt = time.Now()

	return nil
}

func (base *BaseModel) BeforeUpdate(tx *gorm.DB) error {
	base.UpdatedAt = time.Now()
	return nil
}

// NewID generates a primary key: a nanoid, falling back to a trimmed uuid.
func NewID() string {
	id, err := generateNanoid()
	if err != nil {
		id = generateUuid()
	}

	return id
}

func generateNanoid() (string, error) {
	return gonanoid.Generate(alphabets, idLength)
}

func generateUuid() string {
	id := strings.ToUpper(strings.ReplaceAll(uuid.New().String(), "-", ""))
	if len(id) > idLength {
		id = id[:idLength]
	}

	return id
}
