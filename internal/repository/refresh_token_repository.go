package repository

import (
	"time"

	"auth-service/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RefreshTokenRepository interface {
	Create(token *model.RefreshToken) error

	// GetByHash looks a token up by its stored hash. It returns revoked and
	// expired rows too — the service needs to see them to tell "unknown token"
	// apart from "replayed token", which are different incidents.
	GetByHash(hash string) (*model.RefreshToken, error)

	Revoke(id uuid.UUID) error

	// RevokeAllForUser cuts every session of one user, used on password change
	// and when a replayed token suggests the user's tokens have leaked.
	RevokeAllForUser(userID uuid.UUID) (int64, error)

	// DeleteExpired clears rows that can no longer be used, so the table does
	// not grow without bound.
	DeleteExpired(before time.Time) (int64, error)
}

type refreshTokenRepository struct {
	db *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) RefreshTokenRepository {
	return &refreshTokenRepository{db: db}
}

func (r *refreshTokenRepository) Create(token *model.RefreshToken) error {
	return r.db.Create(token).Error
}

func (r *refreshTokenRepository) GetByHash(hash string) (*model.RefreshToken, error) {
	var token model.RefreshToken

	err := r.db.
		Where("token_hash = ?", hash).
		First(&token).
		Error

	if err != nil {
		return nil, err
	}

	return &token, nil
}

func (r *refreshTokenRepository) Revoke(id uuid.UUID) error {
	return r.db.
		Model(&model.RefreshToken{}).
		Where("id = ?", id).
		Update("revoked", true).
		Error
}

func (r *refreshTokenRepository) RevokeAllForUser(userID uuid.UUID) (int64, error) {
	result := r.db.
		Model(&model.RefreshToken{}).
		Where("user_id = ? AND revoked = ?", userID, false).
		Update("revoked", true)

	return result.RowsAffected, result.Error
}

func (r *refreshTokenRepository) DeleteExpired(before time.Time) (int64, error) {
	result := r.db.
		Where("expires_at < ?", before).
		Delete(&model.RefreshToken{})

	return result.RowsAffected, result.Error
}
