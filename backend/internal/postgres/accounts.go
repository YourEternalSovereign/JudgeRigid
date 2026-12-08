package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrAccountExists = errors.New("email is already registered")

func LoginCredentials(ctx context.Context, pool *pgxpool.Pool, email string) (id int64, storedUsername, hash string, err error) {
	err = pool.QueryRow(ctx, `
		select id, username, password_hash from users
		where lower(email collate "C") = $1
	`, email).Scan(&id, &storedUsername, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return
}

type Session struct {
	UserID    int64     `json:"user_id"`
	Username  string    `json:"username"`
	ExpiresAt time.Time `json:"expires_at"`
}

func CreatePasswordSession(ctx context.Context, pool *pgxpool.Pool, id int64, validatedPasswordHash string, hash [32]byte, expires time.Time, replaced []byte) (bool, error) {
	var started bool
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var currentHash string
		err := tx.QueryRow(ctx, "select password_hash from users where id = $1 for share", id).Scan(&currentHash)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if currentHash != validatedPasswordHash {
			return nil
		}
		started = true
		return createSession(ctx, tx, id, hash, expires, replaced)
	})
	return started && err == nil, err
}

func createSession(ctx context.Context, tx pgx.Tx, id int64, hash [32]byte, expires time.Time, replaced []byte) error {
	if replaced != nil {
		if _, err := tx.Exec(ctx, `update user_sessions set revoked_at = now()
			where token_hash = $1 and revoked_at is null`, replaced); err != nil {
			return err
		}
	}
	_, err := tx.Exec(ctx, "insert into user_sessions (user_id, token_hash, expires_at) values ($1,$2,$3)", id, hash[:], expires)
	return err
}

func ReadSession(ctx context.Context, pool *pgxpool.Pool, hash [32]byte) (session Session, err error) {
	err = pool.QueryRow(ctx, `select u.id, u.username, s.expires_at from user_sessions s join users u on u.id = s.user_id
		where s.token_hash = $1 and s.revoked_at is null and s.expires_at > now()`, hash[:]).Scan(&session.UserID, &session.Username, &session.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrSessionNotFound
	}
	return
}

func RevokeSession(ctx context.Context, pool *pgxpool.Pool, hash [32]byte) error {
	_, err := pool.Exec(ctx, "update user_sessions set revoked_at = now() where token_hash = $1 and revoked_at is null", hash[:])
	return err
}

func RevokeUserSessions(ctx context.Context, pool *pgxpool.Pool, userID int64) error {
	_, err := pool.Exec(ctx, `update user_sessions set revoked_at = now()
		where user_id = $1 and revoked_at is null and expires_at > now()`, userID)
	return err
}
