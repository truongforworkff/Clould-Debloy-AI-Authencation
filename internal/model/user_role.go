package model

import "github.com/google/uuid"

type UserRole struct {
	UserID uuid.UUID `gorm:"type:uuid;primaryKey"`

	RoleID uuid.UUID `gorm:"type:uuid;primaryKey"`

	OrgID uuid.UUID `gorm:"type:uuid;primaryKey"`

	User User `gorm:"foreignKey:UserID"`

	Role Role `gorm:"foreignKey:RoleID"`

	Organization Organization `gorm:"foreignKey:OrgID"`
}

func (UserRole) TableName() string {
	return "auth.user_roles"
}
