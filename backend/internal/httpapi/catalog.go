// Package httpapi contains the HTTP handlers for JudgeRigid.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TopicsHandler returns the catalog topics as JSON.
// A little foreplay before the judge gets involved.
func TopicsHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		topics, err := postgres.ListTopics(ctx, pool)
		if err != nil {
			slog.ErrorContext(ctx, "list topics", "error", err)
			http.Error(w, "internal Server Error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(topics); err != nil {
			slog.ErrorContext(ctx, "write topics response", "error", err)
		}
	}
}

func TopicTasksHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		tasks, err := postgres.ListTopicTasks(ctx, pool, r.PathValue("slug"))
		if errors.Is(err, postgres.ErrTopicNotFound) {
			http.Error(w, "topic not found", http.StatusNotFound)
			return
		}
		if err != nil {
			slog.ErrorContext(ctx, "list topic tasks", "error", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(tasks); err != nil {
			slog.ErrorContext(ctx, "write topic tasks response", "error", err)
		}
	}
}

func TaskHandler(pool *pgxpool.Pool) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		task, err := postgres.GetTask(ctx, pool, r.PathValue("slug"))
		if errors.Is(err, postgres.ErrTaskNotFound){
			http.Error(w, "Task not found", http.StatusNotFound)
			return
		}
		if err != nil{
			slog.ErrorContext(ctx, "get task", "error", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(task); err != nil{
			slog.ErrorContext(ctx, "write task response", "error", err)
		}
	}
}