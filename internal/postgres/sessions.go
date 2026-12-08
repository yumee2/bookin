package postgres

import (
	"context"
	"errors"
	"fmt"
	"yumee/booking/internal/booking"

	"gorm.io/gorm"
)

func (r *Repository) StoreSession(ctx context.Context, session booking.Session) error {
	adminSessionModel := AdminSessionModel{
		token_hash: session.TokenHash,
		expires_at: session.ExpiresAt,
		revoked_at: session.RevokedAt,
	}

	if err := r.db.WithContext(ctx).Create(&adminSessionModel).Error; err != nil {
		return fmt.Errorf("store session: %w", err)
	}

	return nil
}

func (r *Repository) FindSession(ctx context.Context, tokenHash string) (*booking.Session, error) {
	var sessionToken AdminSessionModel

	if err := r.db.WithContext(ctx).First(&sessionToken, "token_hash = ?", tokenHash).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, booking.SessionNotFound
		}
		return nil, fmt.Errorf("find session: %w", err)
	}

	return toSession(sessionToken), nil
}
