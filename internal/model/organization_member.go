package model

import (
	"time"

	"github.com/google/uuid"
)

type OrganizationMember struct {
	OrgID  uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID uuid.UUID `gorm:"type:uuid;primaryKey"`

	JoinedAt time.Time `gorm:"column:joined_at"`

	Organization Organization `gorm:"foreignKey:OrgID"`
	User         User         `gorm:"foreignKey:UserID"`
}

func (OrganizationMember) TableName() string {
	return "auth.organization_members"
}
