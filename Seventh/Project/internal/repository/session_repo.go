package repository

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"Project/internal/models"
)

const sessionTTL = 7 * 24 * time.Hour

type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

// Create генерирует токен и сохраняет сессию
func (r *SessionRepository) Create(userID int) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)
	expires := time.Now().Add(sessionTTL).UTC().Format(time.RFC3339)
	_, err := r.db.Exec(
		`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`,
		token, userID, expires,
	)
	return token, err
}

// GetUserByToken возвращает пользователя, если сессия валидна и не истекла
func (r *SessionRepository) GetUserByToken(token string) (*models.User, error) {
	var (
		u       models.User
		expires string
	)
	err := r.db.QueryRow(`
		SELECT u.id, u.email, u.password_hash, s.expires_at
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token = ?`, token).
		Scan(&u.ID, &u.Email, &u.PasswordHash, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	t, err := time.Parse(time.RFC3339, expires)
	if err != nil || time.Now().UTC().After(t) {
		_ = r.Delete(token)
		return nil, ErrUserNotFound
	}
	return &u, nil
}

// Delete удаляет сессию (logout)
func (r *SessionRepository) Delete(token string) error {
	_, err := r.db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	return err
}