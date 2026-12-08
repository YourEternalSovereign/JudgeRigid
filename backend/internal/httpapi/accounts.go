package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var usernamePattern = regexp.MustCompile("^[A-Za-z][A-Za-z0-9_]{2,31}$")

const (
	bcryptCost        = 12
	sessionCookieName = "__Host-judgerigid-session"
	sessionLifetime   = 24 * time.Hour
)

type accountRequest struct {
	Username string `json:"username"`
	Email    string `json:"email,omitempty"`
	Course   int64  `json:"course,omitempty"`
	GroupID  int64  `json:"group_id,omitempty"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func normalizeEmail(value string) (string, bool) {
	value = strings.TrimSpace(value)
	address, err := mail.ParseAddress(value)
	return strings.ToLower(value), err == nil && address.Address == value && len(value) <= 254
}

func RegisterAccountRoutes(mux *http.ServeMux, pool *pgxpool.Pool, limiter RequestLimiter, registration *RegistrationMail) error {
	dummyHash, err := bcrypt.GenerateFromPassword([]byte("no matching account"), bcryptCost)
	if err != nil {
		return err
	}
	hashSlots := make(chan struct{}, 4)
	registerVerificationRoutes(mux, pool, limiter, registration)
	registerPasswordReset(mux, pool, limiter, registration, hashSlots)
	mux.HandleFunc("POST /sessions", limitByAddress(limiter, "login", loginQuota, authHandler(hashSlots, func(req loginRequest) bool {
		_, ok := normalizeEmail(req.Email)
		return ok && len(req.Password) >= 12 && len(req.Password) <= 72
	}, func(ctx context.Context, w http.ResponseWriter, r *http.Request, req loginRequest) error {
		email, _ := normalizeEmail(req.Email)
		loginKey := sha256.Sum256([]byte(email))
		if !admitRequest(ctx, w, limiter, "login:email:"+hex.EncodeToString(loginKey[:]), loginQuota) {
			return nil
		}
		id, username, hash, err := postgres.LoginCredentials(ctx, pool, email)
		if err != nil {
			return err
		}
		if id == 0 {
			hash = string(dummyHash)
		}
		if bcrypt.CompareHashAndPassword([]byte(hash), []byte(req.Password)) != nil || id == 0 {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return nil
		}
		token, expires, replaced := newSessionCredentials(r)
		valid, err := postgres.CreatePasswordSession(ctx, pool, id, hash, sha256.Sum256([]byte(token)), expires, replaced)
		if err != nil {
			return err
		}
		if !valid {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return nil
		}
		setSessionCookie(w, token, expires, int(sessionLifetime.Seconds()))
		writeSession(ctx, w, http.StatusCreated, postgres.Session{UserID: id, Username: username, ExpiresAt: expires})
		return nil
	})))
	mux.HandleFunc("GET /sessions/current", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		token, ok := sessionToken(r)
		if !ok {
			http.Error(w, "active session required", http.StatusUnauthorized)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		session, err := postgres.ReadSession(ctx, pool, sha256.Sum256([]byte(token)))
		if errors.Is(err, postgres.ErrSessionNotFound) {
			http.Error(w, "active session required", http.StatusUnauthorized)
			return
		}
		if err != nil {
			slog.ErrorContext(ctx, "read session", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		writeSession(ctx, w, http.StatusOK, session)
	})
	mux.HandleFunc("DELETE /sessions/current", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		token, ok := sessionToken(r)
		if !ok {
			http.Error(w, "session token required", http.StatusUnauthorized)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		if err := postgres.RevokeSession(ctx, pool, sha256.Sum256([]byte(token))); err != nil {
			slog.ErrorContext(ctx, "revoke session", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		setSessionCookie(w, "", time.Unix(1, 0), -1)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("DELETE /sessions", func(w http.ResponseWriter, r *http.Request) {
		withSubmissionUser(w, r, pool, func(ctx context.Context, userID int64) (any, error) {
			if err := postgres.RevokeUserSessions(ctx, pool, userID); err != nil {
				return nil, err
			}
			setSessionCookie(w, "", time.Unix(1, 0), -1)
			return nil, nil
		})
	})
	return nil
}

func setSessionCookie(w http.ResponseWriter, token string, expires time.Time, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookieName, Value: token, Path: "/", Expires: expires, MaxAge: maxAge,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
	})
}

func sessionToken(r *http.Request) (string, bool) {
	if r.Header.Get("Authorization") != "" {
		return bearerToken(r)
	}
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil || len(cookie.Value) != base64.RawURLEncoding.EncodedLen(32) {
		return "", false
	}
	return cookie.Value, true
}

func writeSession(ctx context.Context, w http.ResponseWriter, status int, session postgres.Session) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(session); err != nil {
		slog.ErrorContext(ctx, "write session", "error", err)
	}
}

func newSessionCredentials(r *http.Request) (string, time.Time, []byte) {
	var token [32]byte
	rand.Read(token[:])
	var replaced []byte
	if old, err := r.Cookie(sessionCookieName); err == nil {
		hash := sha256.Sum256([]byte(old.Value))
		replaced = hash[:]
	}
	return base64.RawURLEncoding.EncodeToString(token[:]), time.Now().UTC().Add(sessionLifetime), replaced
}

func accountHandler(slots chan struct{}, handle func(context.Context, http.ResponseWriter, *http.Request, accountRequest) error) http.HandlerFunc {
	return authHandler(slots, func(req accountRequest) bool {
		return usernamePattern.MatchString(req.Username) && len(req.Password) >= 12 && len(req.Password) <= 72
	}, handle)
}

func authHandler[T any](slots chan struct{}, valid func(T) bool, handle func(context.Context, http.ResponseWriter, *http.Request, T) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		mimeType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mimeType != "application/json" {
			http.Error(w, "application/json required", http.StatusUnsupportedMediaType)
			return
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		decoder.DisallowUnknownFields()
		var req T
		if err := decoder.Decode(&req); err != nil || decoder.Decode(new(json.RawMessage)) != io.EOF || !valid(req) {
			http.Error(w, "invalid account request", http.StatusBadRequest)
			return
		}
		if slots != nil {
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			default:
				w.Header().Set("Retry-After", "1")
				http.Error(w, "too many authentication requests", http.StatusTooManyRequests)
				return
			}
		}
		ctx, cancel := context.WithTimeout(r.Context(), 7*time.Second)
		defer cancel()
		if err := handle(ctx, w, r, req); err != nil {
			slog.ErrorContext(ctx, "account request failed", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
	}
}
