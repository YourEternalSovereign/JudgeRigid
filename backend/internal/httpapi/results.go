package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterSubmissionResults(mux *http.ServeMux, pool *pgxpool.Pool) {
	mux.HandleFunc("GET /submissions", func(w http.ResponseWriter, r *http.Request) {
		withSubmissionUser(w, r, pool, func(ctx context.Context, userID int64) (any, error) {
			var before pgtype.UUID
			if value := r.URL.Query().Get("before"); value != "" {
				if err := before.Scan(value); err != nil {
					return nil, errInvalidSubmissionID
				}
			}
			return postgres.ListSubmissions(ctx, pool, userID, before)
		})
	})
	mux.HandleFunc("GET /submissions/{id}", func(w http.ResponseWriter, r *http.Request) {
		withSubmissionUser(w, r, pool, func(ctx context.Context, userID int64) (any, error) {
			var id pgtype.UUID
			if err := id.Scan(r.PathValue("id")); err != nil {
				return nil, errInvalidSubmissionID
			}
			return postgres.ReadSubmission(ctx, pool, userID, id)
		})
	})
	mux.HandleFunc("GET /submissions/latest/{slug}", func(w http.ResponseWriter, r *http.Request) {
		withSubmissionUser(w, r, pool, func(ctx context.Context, userID int64) (any, error) {
			return postgres.ReadLatestSubmission(ctx, pool, userID, r.PathValue("slug"))
		})
	})
	mux.HandleFunc("POST /submissions/{id}/cancel", func(w http.ResponseWriter, r *http.Request) {
		withSubmissionUser(w, r, pool, func(ctx context.Context, userID int64) (any, error) {
			var id pgtype.UUID
			if err := id.Scan(r.PathValue("id")); err != nil {
				return nil, errInvalidSubmissionID
			}
			return nil, postgres.CancelSubmission(ctx, pool, userID, id)
		})
	})
}

var errInvalidSubmissionID = errors.New("invalid submission UUID")

func withSubmissionUser(w http.ResponseWriter, r *http.Request, pool *pgxpool.Pool,
	handle func(context.Context, int64) (any, error)) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	userID, ok := authorizeSubmission(ctx, w, r, pool)
	if !ok {
		return
	}
	body, err := handle(ctx, userID)
	switch {
	case errors.Is(err, errInvalidSubmissionID):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, postgres.ErrSubmissionNotFound):
		http.Error(w, "submission not found", http.StatusNotFound)
	case errors.Is(err, postgres.ErrTaskNotFound):
		http.Error(w, "task not found", http.StatusNotFound)
	case errors.Is(err, postgres.ErrSubmissionTerminal):
		http.Error(w, "submission is already terminal", http.StatusConflict)
	case err != nil:
		slog.ErrorContext(ctx, "submission status request failed", "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	case body == nil:
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(body); err != nil {
			slog.ErrorContext(ctx, "write submission response", "error", err)
		}
	}
}
