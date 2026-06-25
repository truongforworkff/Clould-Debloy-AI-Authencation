package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	Email    string `gorm:"type:varchar(255);uniqueIndex;not null"`
	Username string `gorm:"type:varchar(100);uniqueIndex"`

	PasswordHash string `gorm:"column:password_hash;type:text"`

	FullName  string `gorm:"column:full_name;type:varchar(255)"`
	AvatarURL string `gorm:"column:avatar_url;type:text"`

	Status string `gorm:"type:varchar(50);default:active"`

	LastLoginAt *time.Time `gorm:"column:last_login_at"`

	CreatedAt time.Time
	UpdatedAt time.Time
}

func (User) TableName() string {
	return "auth.users"
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}
