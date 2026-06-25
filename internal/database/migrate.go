package database

import (
	"auth-service/internal/model"

	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {

	if err := db.Exec(
		"CREATE SCHEMA IF NOT EXISTS auth",
	).Error; err != nil {
		return err
	}

	return db.AutoMigrate(
		&model.User{},
		&model.OAuthIdentity{},
		&model.RefreshToken{},
		&model.Organization{},
		&model.OrganizationMember{},
		&model.Role{},
		&model.UserRole{},
	)
}
