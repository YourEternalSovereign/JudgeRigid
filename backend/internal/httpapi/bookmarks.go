package httpapi

import (
	"context"
	"net/http"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

func RegisterBookmarkRoutes(mux *http.ServeMux, pool *pgxpool.Pool) {
	mux.HandleFunc("GET /bookmarks", func(w http.ResponseWriter, r *http.Request) {
		withSubmissionUser(w, r, pool, func(ctx context.Context, userID int64) (any, error) {
			return postgres.ListBookmarks(ctx, pool, userID)
		})
	})
	mux.HandleFunc("PUT /bookmarks/{slug}", func(w http.ResponseWriter, r *http.Request) {
		withSubmissionUser(w, r, pool, func(ctx context.Context, userID int64) (any, error) {
			return nil, postgres.SaveBookmark(ctx, pool, userID, r.PathValue("slug"))
		})
	})
	mux.HandleFunc("DELETE /bookmarks/{slug}", func(w http.ResponseWriter, r *http.Request) {
		withSubmissionUser(w, r, pool, func(ctx context.Context, userID int64) (any, error) {
			return nil, postgres.DeleteBookmark(ctx, pool, userID, r.PathValue("slug"))
		})
	})
}
