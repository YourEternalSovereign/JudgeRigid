package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type academicGroup struct {
	ID     int64  `json:"id"`
	Course int64  `json:"course"`
	Name   string `json:"name"`
}

type userProfile struct {
	Username string         `json:"username"`
	Bio      string         `json:"bio"`
	Avatar   bool           `json:"avatar"`
	Cover    bool           `json:"cover"`
	Admin    bool           `json:"admin"`
	Staff    bool           `json:"staff"`
	Group    *academicGroup `json:"group"`
}

func RegisterProfileRoutes(mux *http.ServeMux, pool *pgxpool.Pool) {
	mux.HandleFunc("GET /groups", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		rows, err := pool.Query(ctx, "select id, course, name from academic_groups order by course, name")
		if err != nil {
			writeWorkspaceError(ctx, w, err)
			return
		}
		groups, err := pgx.CollectRows(rows, pgx.RowToStructByName[academicGroup])
		if err != nil {
			writeWorkspaceError(ctx, w, err)
			return
		}
		writeWorkspaceJSON(w, groups)
	})
	mux.HandleFunc("GET /profile", func(w http.ResponseWriter, r *http.Request) {
		withSubmissionUser(w, r, pool, func(ctx context.Context, id int64) (any, error) {
			var profile userProfile
			var groupID *int64
			var group academicGroup
			err := pool.QueryRow(ctx, `
                select u.username, coalesce(p.bio, ''), p.avatar is not null, p.cover is not null,
                    u.role = 'admin', u.role = 'admin' or exists (select 1 from academic_groups where reviewer_id = u.id),
                    g.id, coalesce(g.course, 0), coalesce(g.name, '')
                from users u left join user_profiles p on p.user_id = u.id
                left join academic_groups g on g.id = u.group_id where u.id = $1
            `, id).Scan(&profile.Username, &profile.Bio, &profile.Avatar, &profile.Cover, &profile.Admin, &profile.Staff, &groupID, &group.Course, &group.Name)
			if groupID != nil {
				group.ID = *groupID
				profile.Group = &group
			}
			return profile, err
		})
	})
	type bioRequest struct {
		Bio string `json:"bio"`
	}
	mux.HandleFunc("PUT /profile", authHandler(nil, func(req bioRequest) bool {
		return utf8.RuneCountInString(req.Bio) <= 300 && !strings.ContainsRune(req.Bio, 0)
	}, func(ctx context.Context, w http.ResponseWriter, r *http.Request, req bioRequest) error {
		id, ok := authorizeSubmission(ctx, w, r, pool)
		if !ok {
			return nil
		}
		_, err := pool.Exec(ctx, `insert into user_profiles (user_id, bio) values ($1,$2)
            on conflict (user_id) do update set bio = excluded.bio`, id, strings.TrimSpace(req.Bio))
		if err == nil {
			w.WriteHeader(http.StatusNoContent)
		}
		return err
	}))
	for _, column := range []string{"avatar", "cover"} {
		mux.HandleFunc("GET /profile/"+column, func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			defer cancel()
			id, ok := authorizeSubmission(ctx, w, r, pool)
			if !ok {
				return
			}
			var data []byte
			err := pool.QueryRow(ctx, "select "+column+" from user_profiles where user_id = $1", id).Scan(&data)
			if err == pgx.ErrNoRows || (err == nil && len(data) == 0) {
				http.NotFound(w, r)
				return
			}
			if err != nil {
				writeWorkspaceError(ctx, w, err)
				return
			}
			w.Header().Set("Content-Type", "image/jpeg")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			_, _ = w.Write(data)
		})
		saveImage := func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), 7*time.Second)
			defer cancel()
			id, ok := authorizeSubmission(ctx, w, r, pool)
			if !ok {
				return
			}
			var data []byte
			if r.Method == http.MethodPut {
				const maxImageSize = 2 << 20
				input, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxImageSize))
				if err != nil {
					http.Error(w, "image exceeds upload limit", http.StatusRequestEntityTooLarge)
					return
				}
				cfg, _, err := image.DecodeConfig(bytes.NewReader(input))
				if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 2400 || cfg.Height > 2400 || cfg.Width*cfg.Height > 4_000_000 {
					http.Error(w, "invalid image or dimensions", http.StatusBadRequest)
					return
				}
				img, _, err := image.Decode(bytes.NewReader(input))
				if err != nil {
					http.Error(w, "invalid image", http.StatusBadRequest)
					return
				}
				var clean bytes.Buffer
				if err := jpeg.Encode(&clean, img, &jpeg.Options{Quality: 86}); err != nil {
					writeWorkspaceError(ctx, w, err)
					return
				}
				if clean.Len() > maxImageSize {
					http.Error(w, "image exceeds upload limit", http.StatusRequestEntityTooLarge)
					return
				}
				data = clean.Bytes()
			}
			_, err := pool.Exec(ctx, "insert into user_profiles (user_id, "+column+") values ($1,$2) "+
				"on conflict (user_id) do update set "+column+" = excluded."+column, id, data)
			if err != nil {
				writeWorkspaceError(ctx, w, err)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		}
		mux.HandleFunc("PUT /profile/"+column, saveImage)
		mux.HandleFunc("DELETE /profile/"+column, saveImage)
	}
}

func writeWorkspaceJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

func writeWorkspaceError(ctx context.Context, w http.ResponseWriter, err error) {
	slog.ErrorContext(ctx, "workspace request failed", "error", err)
	http.Error(w, "internal server error", http.StatusInternalServerError)
}
