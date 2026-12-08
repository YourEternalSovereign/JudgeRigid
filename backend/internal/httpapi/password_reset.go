package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type passwordResetStart struct {
	Email string `json:"email"`
}

type passwordResetFinish struct {
	ID       string `json:"id"`
	Code     string `json:"code"`
	Password string `json:"password"`
}

func registerPasswordReset(mux *http.ServeMux, pool *pgxpool.Pool, limiter RequestLimiter, mail *RegistrationMail, hashSlots chan struct{}) {
	mailSlots := make(chan struct{}, 8)
	mux.HandleFunc("POST /accounts/password-reset", limitByAddress(limiter, "reset-start", registrationQuota, authHandler(nil, func(req passwordResetStart) bool {
		_, ok := normalizeEmail(req.Email)
		return ok
	}, func(ctx context.Context, w http.ResponseWriter, _ *http.Request, req passwordResetStart) error {
		if mail == nil || mail.SendPasswordReset == nil {
			http.Error(w, "password reset unavailable", http.StatusServiceUnavailable)
			return nil
		}
		email, _ := normalizeEmail(req.Email)
		digest := keyedHash(mail.CodeKey, "reset:recipient:"+email)
		if !admitRequest(ctx, w, limiter, "reset:recipient:"+base64.RawURLEncoding.EncodeToString(digest[:]), recipientQuota) {
			return nil
		}
		select {
		case mailSlots <- struct{}{}:
		default:
			w.Header().Set("Retry-After", "5")
			http.Error(w, "password reset busy", http.StatusTooManyRequests)
			return nil
		}
		queued := false
		defer func() {
			if !queued {
				<-mailSlots
			}
		}()
		var token [32]byte
		rand.Read(token[:])
		id := base64.RawURLEncoding.EncodeToString(token[:])
		code, err := generateEmailCode()
		if err != nil {
			return err
		}
		expires := time.Now().UTC().Add(10 * time.Minute)
		found, err := postgres.StartPasswordReset(ctx, pool, email, sha256.Sum256([]byte(id)),
			keyedHash(mail.CodeKey, "reset:"+id+":"+code), expires)
		if err != nil {
			return err
		}
		if found {
			queued = true
			go func() {
				defer func() { <-mailSlots }()
				sendContext, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
				defer cancel()
				if err := mail.SendPasswordReset(sendContext, email, code); err != nil {
					slog.Warn("password reset delivery failed", "error", err)
				}
			}()
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		return json.NewEncoder(w).Encode(struct {
			ID        string    `json:"id"`
			ExpiresAt time.Time `json:"expires_at"`
		}{id, expires})
	})))

	mux.HandleFunc("POST /accounts/password-reset/complete", limitByAddress(limiter, "reset-verify", codeAttemptsQuota, authHandler(hashSlots, func(req passwordResetFinish) bool {
		return validRegistrationID(req.ID) && emailCodePattern.MatchString(req.Code) && len(req.Password) >= 12 && len(req.Password) <= 72
	}, func(ctx context.Context, w http.ResponseWriter, _ *http.Request, req passwordResetFinish) error {
		if mail == nil || mail.SendPasswordReset == nil {
			http.Error(w, "password reset unavailable", http.StatusServiceUnavailable)
			return nil
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
		if err != nil {
			return err
		}
		success, err := postgres.ResetPassword(ctx, pool, sha256.Sum256([]byte(req.ID)),
			keyedHash(mail.CodeKey, "reset:"+req.ID+":"+req.Code), string(hash))
		if err != nil {
			return err
		}
		if !success {
			http.Error(w, "invalid or expired reset code", http.StatusUnprocessableEntity)
			return nil
		}
		setSessionCookie(w, "", time.Unix(1, 0), -1)
		w.WriteHeader(http.StatusNoContent)
		return nil
	})))
}
