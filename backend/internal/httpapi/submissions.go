package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxSubmissionBody = 2 << 20
	maxSourceBytes    = 256 << 10
)

type submissionRequest struct {
	TaskSlug   string `json:"task_slug"`
	SourceCode string `json:"source_code"`
}

func CreateSubmissionHandler(pool *pgxpool.Pool, executionProfileID int64, limiter RequestLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		userID, ok := authorizeSubmission(ctx, w, r, pool)
		if !ok {
			return
		}
		if executionProfileID == 0 {
			http.Error(w, "submission execution profile is unavailable", http.StatusServiceUnavailable)
			return
		}
		if !admitRequest(ctx, w, limiter, "submission:user:"+strconv.FormatInt(userID, 10), submissionQuota) {
			return
		}
		keys := r.Header.Values("Idempotency-Key")
		if len(keys) != 1 || len(keys[0]) == 0 || len(keys[0]) > 128 ||
			strings.ContainsAny(keys[0], " \t\r\n,") {
			http.Error(w, "valid Idempotency-Key required", http.StatusBadRequest)
			return
		}
		contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || contentType != "application/json" {
			http.Error(w, "application/json required", http.StatusUnsupportedMediaType)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxSubmissionBody)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		var request submissionRequest
		if err := decoder.Decode(&request); err != nil {
			writeInvalidSubmission(w, err)
			return
		}
		if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
			writeInvalidSubmission(w, err)
			return
		}
		if len(request.TaskSlug) == 0 || len(request.TaskSlug) > 128 ||
			strings.ContainsRune(request.TaskSlug, '\x00') ||
			strings.TrimSpace(request.SourceCode) == "" || strings.ContainsRune(request.SourceCode, '\x00') {
			http.Error(w, "valid task_slug and source_code required", http.StatusBadRequest)
			return
		}
		if len(request.SourceCode) > maxSourceBytes {
			http.Error(w, "source_code exceeds 256 KiB", http.StatusRequestEntityTooLarge)
			return
		}

		receipt, err := postgres.CreateSubmission(ctx, pool, postgres.CreateSubmissionParams{
			UserID: userID, ExecutionProfileID: executionProfileID, TaskSlug: request.TaskSlug,
			SourceCode: request.SourceCode, IdempotencyKey: keys[0],
		})
		switch {
		case errors.Is(err, postgres.ErrIdempotencyConflict):
			http.Error(w, "Idempotency-Key already used for a different request", http.StatusConflict)
			return
		case errors.Is(err, postgres.ErrSubmissionTask):
			http.Error(w, "task unavailable for automated judging", http.StatusNotFound)
			return
		case err != nil:
			slog.ErrorContext(ctx, "create submission", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		if err := json.NewEncoder(w).Encode(receipt); err != nil {
			slog.ErrorContext(ctx, "write submission receipt", "error", err)
		}
	}
}

func authorizeSubmission(ctx context.Context, w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool) (int64, bool) {
	w.Header().Set("Cache-Control", "no-store")
	if token, ok := sessionToken(r); ok {
		userID, err := postgres.FindSessionUser(ctx, pool, sha256.Sum256([]byte(token)))
		if err == nil {
			return userID, true
		}
		if !errors.Is(err, postgres.ErrSessionNotFound) {
			slog.ErrorContext(ctx, "read submission session", "error", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return 0, false
		}
	}
	w.Header().Set("WWW-Authenticate", "Bearer")
	http.Error(w, "active session required", http.StatusUnauthorized)
	return 0, false
}

func writeInvalidSubmission(w http.ResponseWriter, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
		return
	}
	http.Error(w, "invalid submission JSON", http.StatusBadRequest)
}

func bearerToken(r *http.Request) (string, bool) {
	scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	return token, ok && strings.EqualFold(scheme, "Bearer") && len(token) > 0 && len(token) <= 512 &&
		!strings.ContainsAny(token, " \t\r\n,")
}
