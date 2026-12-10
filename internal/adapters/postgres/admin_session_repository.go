package postgres

import (
	"context"
	"errors"
	"fmt"

	"yumee/booking/internal/application/adminauth"

	"gorm.io/gorm"
)

var _ adminauth.Repository = (*AdminSessionRepository)(nil)

type AdminSessionRepository struct {
	db *gorm.DB
}

func NewAdminSessionRepository(db *gorm.DB) *AdminSessionRepository {
	return &AdminSessionRepository{db: db}
}

func (r *AdminSessionRepository) StoreSession(ctx context.Context, session adminauth.Session) error {
	model := AdminSessionModel{TokenHash: session.TokenHash, ExpiresAt: session.ExpiresAt, RevokedAt: session.RevokedAt}
	if err := r.db.WithContext(ctx).Create(&model).Error; err != nil {
		return fmt.Errorf("store session: %w", err)
	}
	return nil
}

func (r *AdminSessionRepository) FindSession(ctx context.Context, tokenHash string) (*adminauth.Session, error) {
	var model AdminSessionModel
	if err := r.db.WithContext(ctx).First(&model, "token_hash = ?", tokenHash).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, adminauth.ErrSessionNotFound
		}
		return nil, fmt.Errorf("find session: %w", err)
	}
	return toSession(model), nil
}
