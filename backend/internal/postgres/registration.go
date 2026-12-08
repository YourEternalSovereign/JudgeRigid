package postgres

import (
	"context"
	"crypto/subtle"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrGroupNotFound       = errors.New("academic group not found")
	ErrRegistrationExpired = errors.New("registration expired")
	ErrResendTooEarly      = errors.New("resend cooldown")
	ErrInvalidEmailCode    = errors.New("invalid or expired email code")
)

type RegistrationTimes struct {
	CodeExpiresAt time.Time `json:"code_expires_at"`
	ResendAt      time.Time `json:"resend_at"`
	ExpiresAt     time.Time `json:"expires_at"`
}

func StartRegistration(ctx context.Context, pool *pgxpool.Pool, username, email, passwordHash string, course, groupID int64, challengeHash, codeHash [32]byte) (times RegistrationTimes, err error) {
	err = pool.QueryRow(ctx, `
		with expired as (
			select challenge_hash from pending_registrations where expires_at <= now()
			order by expires_at limit 64 for update skip locked
		), cleanup as (
			delete from pending_registrations where challenge_hash in (select challenge_hash from expired)
		)
		insert into pending_registrations (
			challenge_hash, username, email, password_hash, group_id, code_hash, code_expires_at, resend_at, expires_at
		)
		select $1, $2, $3, $4, g.id, $5, now() + interval '10 minutes', now() + interval '60 seconds', now() + interval '1 hour'
		from academic_groups g where g.id = $6 and g.course = $7 and not exists (
			select 1 from users where lower(email collate "C") = $3
		)
		returning code_expires_at, resend_at, expires_at
	`, challengeHash[:], username, email, passwordHash, codeHash[:], groupID, course).Scan(&times.CodeExpiresAt, &times.ResendAt, &times.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		var exists bool
		if queryErr := pool.QueryRow(ctx, "select exists (select 1 from academic_groups where id = $1 and course = $2)", groupID, course).Scan(&exists); queryErr != nil {
			return times, queryErr
		}
		err = ErrGroupNotFound
		if exists {
			err = ErrAccountExists
		}
	}
	return times, err
}

func RegistrationRecipient(ctx context.Context, pool *pgxpool.Pool, challengeHash [32]byte) (email string, retryAfter int, err error) {
	err = pool.QueryRow(ctx, `
		select email, greatest(0, ceil(extract(epoch from resend_at - now())))::int
		from pending_registrations where challenge_hash = $1 and expires_at > now()
	`, challengeHash[:]).Scan(&email, &retryAfter)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrRegistrationExpired
	}
	return email, retryAfter, err
}

func RotateRegistrationCode(ctx context.Context, pool *pgxpool.Pool, challengeHash, codeHash [32]byte) (times RegistrationTimes, err error) {
	err = pool.QueryRow(ctx, `
		update pending_registrations
		set code_hash = $2, code_expires_at = least(now() + interval '10 minutes', expires_at),
			resend_at = now() + interval '60 seconds', failed_attempts = 0
		where challenge_hash = $1 and expires_at > now() and resend_at <= now()
		returning code_expires_at, resend_at, expires_at
	`, challengeHash[:], codeHash[:]).Scan(&times.CodeExpiresAt, &times.ResendAt, &times.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		err = ErrResendTooEarly
	}
	return times, err
}

func VerifyRegistration(ctx context.Context, pool *pgxpool.Pool, challengeHash, codeHash, sessionHash [32]byte, expires time.Time, replaced []byte) (session Session, err error) {
	var outcome error
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var email, passwordHash string
		var expected []byte
		var attempts int
		var groupID *int64
		var codeExpired, registrationExpired bool
		err := tx.QueryRow(ctx, `
			select username, email, password_hash, group_id, code_hash, failed_attempts,
				code_expires_at <= clock_timestamp(), expires_at <= clock_timestamp()
			from pending_registrations where challenge_hash = $1 for update
		`, challengeHash[:]).Scan(&session.Username, &email, &passwordHash, &groupID, &expected, &attempts, &codeExpired, &registrationExpired)
		if errors.Is(err, pgx.ErrNoRows) || registrationExpired || (err == nil && groupID == nil) {
			outcome = ErrRegistrationExpired
			return nil
		}
		if err != nil {
			return err
		}
		if codeExpired || attempts >= 5 {
			outcome = ErrInvalidEmailCode
			return nil
		}
		if subtle.ConstantTimeCompare(expected, codeHash[:]) != 1 {
			outcome = ErrInvalidEmailCode
			_, err := tx.Exec(ctx, "update pending_registrations set failed_attempts = failed_attempts + 1 where challenge_hash = $1", challengeHash[:])
			return err
		}

		err = tx.QueryRow(ctx, `
			insert into users (username, email, password_hash, email_verified_at, group_id)
			values ($1, $2, $3, now(), $4) on conflict do nothing returning id
		`, session.Username, email, passwordHash, groupID).Scan(&session.UserID)
		if errors.Is(err, pgx.ErrNoRows) {
			outcome = ErrAccountExists
		} else if err != nil {
			return err
		} else if err := createSession(ctx, tx, session.UserID, sessionHash, expires, replaced); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "delete from pending_registrations where challenge_hash = $1", challengeHash[:])
		return err
	})
	if err != nil {
		return Session{}, err
	}
	session.ExpiresAt = expires
	return session, outcome
}
