package postgres

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultProfileKey = "cpp23-nsjail-v1"

type ExecutionProfile struct {
	ID  int64
	Key string
}

func ExecutionProfileFromEnv(getenv func(string) string) (ExecutionProfile, error) {
	if value := strings.TrimSpace(getenv("JUDGE_EXECUTION_PROFILE_ID")); value != "" {
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil || id <= 0 {
			return ExecutionProfile{}, errors.New("JUDGE_EXECUTION_PROFILE_ID must be a positive integer")
		}
		return ExecutionProfile{ID: id}, nil
	}
	key := strings.TrimSpace(getenv("JUDGE_EXECUTION_PROFILE_KEY"))
	if key == "" {
		key = defaultProfileKey
	}
	return ExecutionProfile{Key: key}, nil
}

func (p ExecutionProfile) Resolve(ctx context.Context, pool *pgxpool.Pool) (int64, error) {
	var id int64
	if p.ID != 0 {
		err := pool.QueryRow(ctx, "select id from execution_profiles where language = 'cpp' and id = $1", p.ID).Scan(&id)
		if err != nil {
			return 0, fmt.Errorf("resolve C++ execution profile ID %d: %w", p.ID, err)
		}
		return id, nil
	}
	err := pool.QueryRow(ctx, "select id from execution_profiles where language = 'cpp' and profile_key = $1", p.Key).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("resolve C++ execution profile %q: %w", p.Key, err)
	}
	return id, nil
}
