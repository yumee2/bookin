package booking

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

const AdminSessionLifetime = 7 * 24 * time.Hour

type AdminSessionRepository interface {
	StoreSession(ctx context.Context, session Session) error
	FindSession(ctx context.Context, tokenHash string) (*Session, error)
}

type AdminSessionService struct {
	repository    AdminSessionRepository
	adminLogin    string
	adminPassword string
}

func NewAdminSessionService(repository AdminSessionRepository, adminLogin, adminPassword string) *AdminSessionService {
	return &AdminSessionService{
		repository:    repository,
		adminLogin:    adminLogin,
		adminPassword: adminPassword,
	}
}

// CreateSession checks the configured admin credentials and stores a hash of a new token.
func (s *AdminSessionService) CreateSession(ctx context.Context, login, password string) (string, time.Time, error) {
	loginMatches := constantTimeEqual(login, s.adminLogin)
	passwordMatches := constantTimeEqual(password, s.adminPassword)
	if loginMatches != 1 || passwordMatches != 1 {
		return "", time.Time{}, InvalidAdminCredentials
	}

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", time.Time{}, fmt.Errorf("generate admin session token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(tokenBytes)
	tokenHash := sha256.Sum256([]byte(token))
	expiresAt := time.Now().Add(AdminSessionLifetime)
	if err := s.repository.StoreSession(ctx, Session{
		TokenHash: hex.EncodeToString(tokenHash[:]),
		ExpiresAt: expiresAt,
	}); err != nil {
		return "", time.Time{}, fmt.Errorf("store admin session: %w", err)
	}

	return token, expiresAt, nil
}

// ValidateSessionToken checks that a raw cookie token maps to a live session.
func (s *AdminSessionService) ValidateSessionToken(ctx context.Context, token string) error {
	if len(token) != 43 {
		return SessionNotFound
	}
	decodedToken, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(decodedToken) != 32 {
		return SessionNotFound
	}

	tokenHash := sha256.Sum256([]byte(token))
	session, err := s.repository.FindSession(ctx, hex.EncodeToString(tokenHash[:]))
	if err != nil {
		if errors.Is(err, SessionNotFound) {
			return SessionNotFound
		}
		return fmt.Errorf("find admin session: %w", err)
	}
	if session.RevokedAt != nil || !time.Now().Before(session.ExpiresAt) {
		return SessionNotFound
	}
	return nil
}

func constantTimeEqual(left, right string) int {
	leftHash := sha256.Sum256([]byte(left))
	rightHash := sha256.Sum256([]byte(right))
	return subtle.ConstantTimeCompare(leftHash[:], rightHash[:])
}
