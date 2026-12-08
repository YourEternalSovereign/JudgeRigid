package postgres

import (
	"context"
	"crypto/subtle"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func StartPasswordReset(ctx context.Context, pool *pgxpool.Pool, email string, challenge, code [32]byte, expires time.Time) (bool, error) {
	tag, err := pool.Exec(ctx, `
		with expired as (
			select challenge_hash from password_reset_challenges where expires_at <= now()
			order by expires_at limit 64 for update skip locked
		), cleanup as (
			delete from password_reset_challenges where challenge_hash in (select challenge_hash from expired)
		)
		insert into password_reset_challenges (challenge_hash, user_id, code_hash, expires_at)
		select $1, id, $2, $3 from users
		where lower(email collate "C") = $4 and email_verified_at is not null
	`, challenge[:], code[:], expires, email)
	return tag.RowsAffected() == 1, err
}

func ResetPassword(ctx context.Context, pool *pgxpool.Pool, challenge, code [32]byte, passwordHash string) (bool, error) {
	success := false
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var userID int64
		// Serialize resets and password logins for the same account before locking any challenge.
		err := tx.QueryRow(ctx, `
			select u.id from users u
			join password_reset_challenges c on c.user_id = u.id and c.challenge_hash = $1
			for update of u
		`, challenge[:]).Scan(&userID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		var expected []byte
		err = tx.QueryRow(ctx, `
			select code_hash from password_reset_challenges
			where challenge_hash = $1 and expires_at > clock_timestamp() and failed_attempts < 5 for update
		`, challenge[:]).Scan(&expected)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if subtle.ConstantTimeCompare(expected, code[:]) != 1 {
			_, err = tx.Exec(ctx, `update password_reset_challenges set failed_attempts = failed_attempts + 1 where challenge_hash = $1`, challenge[:])
			return err
		}
		if _, err := tx.Exec(ctx, `update users set password_hash = $2 where id = $1`, userID, passwordHash); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update user_sessions set revoked_at = now() where user_id = $1 and revoked_at is null and expires_at > now()`, userID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `delete from password_reset_challenges where user_id = $1`, userID); err != nil {
			return err
		}
		success = true
		return nil
	})
	return success && err == nil, err
}
