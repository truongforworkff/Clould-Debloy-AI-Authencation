package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OAuthIdentity struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey"`

	UserID uuid.UUID `gorm:"type:uuid;not null;index"`

	Provider       string `gorm:"type:varchar(50);not null"`
	ProviderUserID string `gorm:"column:provider_user_id;type:varchar(255);not null"`

	Email            string `gorm:"type:varchar(255)"`
	ProviderUsername string `gorm:"column:provider_username;type:varchar(255)"`

	AccessToken  string `gorm:"column:access_token;type:text"`
	RefreshToken string `gorm:"column:refresh_token;type:text"`

	ExpiresAt *time.Time `gorm:"column:expires_at"`

	CreatedAt time.Time

	User User `gorm:"foreignKey:UserID"`
}

func (OAuthIdentity) TableName() string {
	return "auth.oauth_identities"
}

func (o *OAuthIdentity) BeforeCreate(tx *gorm.DB) error {
	if o.ID == uuid.Nil {
		o.ID = uuid.New()
	}
	return nil
}
