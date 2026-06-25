package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RefreshToken struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	UserID uuid.UUID `gorm:"type:uuid;not null;index"`

	TokenHash string `gorm:"column:token_hash;type:text;not null"`

	ExpiresAt time.Time `gorm:"column:expires_at"`

	Revoked bool `gorm:"default:false"`

	CreatedAt time.Time

	User User `gorm:"foreignKey:UserID"`
}

func (RefreshToken) TableName() string {
	return "auth.refresh_tokens"
}

func (r *RefreshToken) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}
