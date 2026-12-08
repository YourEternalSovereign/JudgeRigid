// Package testsupport provisions isolated PostgreSQL schemas from the real migrations.
package testsupport

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const Token = "judge-integration-test-session"

type Fixture struct {
	DSN                  string
	Pool                 *pgxpool.Pool
	UserID, OtherUserID  int64
	VersionID, ProfileID int64
	TestID               int64
}

func Database(t testing.TB) Fixture {
	t.Helper()
	dsn := os.Getenv("JUDGE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("JUDGE_TEST_DATABASE_URL is required for PostgreSQL integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	name := "judge_test_" + hex.EncodeToString(randBytes(8))
	if _, err := admin.Exec(ctx, "create schema "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := admin.Exec(ctx, "drop schema "+name+" cascade"); err != nil {
			t.Error(err)
		}
	})
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = name
	sqlDB := stdlib.OpenDB(*cfg.ConnConfig)
	defer sqlDB.Close()

	_, file, _, _ := runtime.Caller(0)
	migrations := filepath.Join(filepath.Dir(file), "..", "..", "migrations")
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, os.DirFS(migrations))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatal(err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	target, err := url.Parse(dsn)
	if err != nil || target.Scheme == "" || target.Host == "" {
		t.Fatal("JUDGE_TEST_DATABASE_URL must be a PostgreSQL URL")
	}
	options := target.Query()
	options.Set("search_path", name)
	target.RawQuery = options.Encode()
	f := Fixture{Pool: pool, DSN: target.String()}
	scan := func(id *int64, sql string, args ...any) {
		t.Helper()
		if err := pool.QueryRow(ctx, sql, args...).Scan(id); err != nil {
			t.Fatal(err)
		}
	}
	scan(&f.UserID, "insert into users(username,email,password_hash) values ('one','one@example.test','n/a') returning id")
	scan(&f.OtherUserID, "insert into users(username,email,password_hash) values ('two','two@example.test','n/a') returning id")
	var topic, task, session int64
	hash := sha256.Sum256([]byte(Token))
	scan(&session, "insert into user_sessions(user_id,token_hash,expires_at) values ($1,$2,now()+interval '1 hour') returning id", f.UserID, hash[:])
	hash = sha256.Sum256([]byte(Token + "-other"))
	scan(&session, "insert into user_sessions(user_id,token_hash,expires_at) values ($1,$2,now()+interval '1 hour') returning id", f.OtherUserID, hash[:])
	scan(&topic, "insert into topics(slug,title) values ('basic','Basic') returning id")
	scan(&task, "insert into tasks(topic_id,slug) values ($1,'sample') returning id", topic)
	scan(&f.VersionID, `insert into task_versions
		(task_id,version,title,statement,checker_kind,time_limit_ms,memory_limit_bytes,output_limit_bytes,published_at,submission_kind)
		values ($1,1,'Sample','Statement','alic_iotest_v1',500,67108864,2048,now(),'program') returning id`, task)
	if _, err := pool.Exec(ctx, "update tasks set published_version_id=$1 where id=$2", f.VersionID, task); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "insert into task_examples values ($1,1,'abc','abc')", f.VersionID); err != nil {
		t.Fatal(err)
	}
	scan(&f.TestID, `insert into test_cases(task_version_id,position,input,expected_outputs)
		values ($1,1,'abc',array['abc'::bytea]) returning id`, f.VersionID)
	scan(&f.ProfileID, `insert into execution_profiles(language,image_digest,compile_args,runner_version)
		values ('cpp','integration',array['-std=c++23'],'test') returning id`)
	return f
}

func randBytes(n int) []byte {
	data := make([]byte, n)
	rand.Read(data)
	return data
}
