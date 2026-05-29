package web

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"example.com/cmd/database"
)

const SessionCookie = "session_id"
const SessionTTL = 24 * time.Hour
const SessionTTLRemember = 30 * 24 * time.Hour

type Session struct {
	ID        string
	UserID    int
	ExpiresAt time.Time
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	return hex.EncodeToString(b), err
}

func CreateToken(ctx context.Context, userID int, remember string) (*Session, error) {
	token, err := generateToken()
	dbpool := database.GetDatabase()
	if err != nil {
		return nil, err
	}
	var expiresAt time.Time
	if remember == "on" {
		expiresAt = time.Now().Add(SessionTTLRemember)
	} else {
		expiresAt = time.Now().Add(SessionTTL)
	}

	_, err = dbpool.Exec(ctx, `
        INSERT INTO sessions (id, user_id, expires_at)
        VALUES ($1, $2, $3)
    `, token, userID, expiresAt)
	if err != nil {
		return nil, err
	}

	return &Session{ID: token, UserID: userID, ExpiresAt: expiresAt}, nil
}

func GetSession(ctx context.Context, token string) (*Session, error) {
	var session Session
	dbpool := database.GetDatabase()

	err := dbpool.QueryRow(ctx, `
        UPDATE sessions
        SET last_seen = NOW()
        WHERE id = $1 AND expires_at > NOW()
        RETURNING id, user_id, expires_at
    `, token).Scan(&session.ID, &session.UserID, &session.ExpiresAt)
	if err != nil {
		return nil, err
	}

	return &session, nil
}

func DeleteSession(ctx context.Context, token string) error {
	dbpool := database.GetDatabase()
	_, err := dbpool.Exec(ctx, `DELETE FROM sessions WHERE id = $1`, token)
	return err
}

func DeleteExpiredSessions(ctx context.Context) error {
	dbpool := database.GetDatabase()
	_, err := dbpool.Exec(ctx, `DELETE FROM sessions WHERE expires_at < NOW()`)
	return err
}

func DeleteAllSessionsForUser(ctx context.Context, userID int) error {
	dbpool := database.GetDatabase()
	_, err := dbpool.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID)
	return err
}
