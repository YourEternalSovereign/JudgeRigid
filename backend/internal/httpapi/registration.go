package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/ratelimit"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var (
	emailCodePattern  = regexp.MustCompile("^[0-9]{6}$")
	codeAttemptsQuota = ratelimit.Policy{Burst: 12, Interval: 5 * time.Second}
	recipientQuota    = ratelimit.Policy{Burst: 4, Interval: 15 * time.Minute}
)

type RegistrationMail struct {
	CodeKey           [32]byte
	SendCode          func(context.Context, string, string) error
	SendPasswordReset func(context.Context, string, string) error
}

type registrationReceipt struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	EmailSent bool   `json:"email_sent"`
	postgres.RegistrationTimes
}

type verificationRequest struct {
	ID   string `json:"id"`
	Code string `json:"code"`
}

type resendRequest struct {
	ID string `json:"id"`
}

func registerVerificationRoutes(mux *http.ServeMux, pool *pgxpool.Pool, limiter RequestLimiter, registration *RegistrationMail) {
	mux.HandleFunc("POST /accounts", limitByAddress(limiter, "register", registrationQuota, accountHandler(make(chan struct{}, 4), func(ctx context.Context, w http.ResponseWriter, _ *http.Request, req accountRequest) error {
		email, valid := normalizeEmail(req.Email)
		if !valid {
			http.Error(w, "valid email required", http.StatusBadRequest)
			return nil
		}
		if registration == nil {
			http.Error(w, "email registration unavailable", http.StatusServiceUnavailable)
			return nil
		}
		if req.Course < 1 || req.Course > 6 || req.GroupID <= 0 {
			http.Error(w, "course and group required", http.StatusBadRequest)
			return nil
		}
		if !admitEmail(ctx, w, limiter, registration.CodeKey, email) {
			return nil
		}
		passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcryptCost)
		if err != nil {
			return err
		}
		var challenge [32]byte
		rand.Read(challenge[:])
		id := base64.RawURLEncoding.EncodeToString(challenge[:])
		code, err := generateEmailCode()
		if err != nil {
			return err
		}
		times, err := postgres.StartRegistration(ctx, pool, req.Username, email, string(passwordHash), req.Course, req.GroupID, sha256.Sum256([]byte(id)), keyedHash(registration.CodeKey, id+":"+code))
		if registrationError(w, err) {
			return nil
		}
		if err != nil {
			return err
		}
		sendVerificationReceipt(ctx, w, registration, id, email, code, times)
		return nil
	})))

	validateCode := func(req verificationRequest) bool {
		return validRegistrationID(req.ID) && emailCodePattern.MatchString(req.Code)
	}
	mux.HandleFunc("POST /accounts/verification", limitByAddress(limiter, "verify-email", codeAttemptsQuota, authHandler(nil, validateCode, func(ctx context.Context, w http.ResponseWriter, r *http.Request, req verificationRequest) error {
		if registration == nil {
			http.Error(w, "email registration unavailable", http.StatusServiceUnavailable)
			return nil
		}
		token, expires, replaced := newSessionCredentials(r)
		session, err := postgres.VerifyRegistration(ctx, pool, sha256.Sum256([]byte(req.ID)), keyedHash(registration.CodeKey, req.ID+":"+req.Code), sha256.Sum256([]byte(token)), expires, replaced)
		if registrationError(w, err) {
			return nil
		}
		if err != nil {
			return err
		}
		setSessionCookie(w, token, expires, int(sessionLifetime.Seconds()))
		writeSession(ctx, w, http.StatusCreated, session)
		return nil
	})))

	mux.HandleFunc("POST /accounts/verification/resend", limitByAddress(limiter, "resend-email", registrationQuota, authHandler(make(chan struct{}, 4), func(req resendRequest) bool {
		return validRegistrationID(req.ID)
	}, func(ctx context.Context, w http.ResponseWriter, _ *http.Request, req resendRequest) error {
		if registration == nil {
			http.Error(w, "email registration unavailable", http.StatusServiceUnavailable)
			return nil
		}
		challengeHash := sha256.Sum256([]byte(req.ID))
		email, retryAfter, err := postgres.RegistrationRecipient(ctx, pool, challengeHash)
		if registrationError(w, err) {
			return nil
		}
		if err != nil {
			return err
		}
		if retryAfter > 0 {
			resendTooEarly(w, retryAfter)
			return nil
		}
		if !admitEmail(ctx, w, limiter, registration.CodeKey, email) {
			return nil
		}
		code, err := generateEmailCode()
		if err != nil {
			return err
		}
		times, err := postgres.RotateRegistrationCode(ctx, pool, challengeHash, keyedHash(registration.CodeKey, req.ID+":"+code))
		if errors.Is(err, postgres.ErrResendTooEarly) {
			resendTooEarly(w, 60)
			return nil
		}
		if err != nil {
			return err
		}
		sendVerificationReceipt(ctx, w, registration, req.ID, email, code, times)
		return nil
	})))
}

func validRegistrationID(id string) bool {
	value, err := base64.RawURLEncoding.Strict().DecodeString(id)
	return err == nil && len(value) == 32 && len(id) == base64.RawURLEncoding.EncodedLen(32)
}

func generateEmailCode() (string, error) {
	number, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", number.Int64()), nil
}

func keyedHash(key [32]byte, value string) [32]byte {
	mac := hmac.New(sha256.New, key[:])
	mac.Write([]byte(value))
	var hash [32]byte
	mac.Sum(hash[:0])
	return hash
}

func admitEmail(ctx context.Context, w http.ResponseWriter, limiter RequestLimiter, key [32]byte, email string) bool {
	digest := keyedHash(key, "recipient:"+email)
	return admitRequest(ctx, w, limiter, "registration:recipient:"+base64.RawURLEncoding.EncodeToString(digest[:]), recipientQuota)
}

func sendVerificationReceipt(ctx context.Context, w http.ResponseWriter, registration *RegistrationMail, id, email, code string, times postgres.RegistrationTimes) {
	err := registration.SendCode(ctx, email, code)
	if err != nil {
		slog.WarnContext(ctx, "registration email delivery failed", "error", err)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	if err := json.NewEncoder(w).Encode(registrationReceipt{ID: id, Email: email, EmailSent: err == nil, RegistrationTimes: times}); err != nil {
		slog.ErrorContext(ctx, "write registration receipt", "error", err)
	}
}

func registrationError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, postgres.ErrGroupNotFound):
		http.Error(w, "invalid course or group", http.StatusBadRequest)
	case errors.Is(err, postgres.ErrAccountExists):
		http.Error(w, "email already registered", http.StatusConflict)
	case errors.Is(err, postgres.ErrRegistrationExpired):
		http.Error(w, "registration expired", http.StatusGone)
	case errors.Is(err, postgres.ErrInvalidEmailCode):
		http.Error(w, "invalid or expired verification code", http.StatusUnprocessableEntity)
	default:
		return false
	}
	return true
}

func resendTooEarly(w http.ResponseWriter, retryAfter int) {
	w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
	http.Error(w, "resend cooldown", http.StatusTooManyRequests)
}
