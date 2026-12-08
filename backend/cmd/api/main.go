package main

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/brevo"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/httpapi"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/ratelimit"
)

func run(ctx context.Context) error {
	registration, err := registrationFromEnv(os.Getenv)
	if err != nil {
		return err
	}
	pool, err := postgres.OpenPool(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("open PostgreSQL pool: %w", err)
	}
	defer pool.Close()

	profile, err := postgres.ExecutionProfileFromEnv(os.Getenv)
	if err != nil {
		return err
	}
	var trustedProxy netip.Addr
	if value := os.Getenv("JUDGE_TRUSTED_PROXY_ADDR"); value != "" {
		trustedProxy, err = netip.ParseAddr(value)
		if err != nil || trustedProxy.Zone() != "" {
			return errors.New("JUDGE_TRUSTED_PROXY_ADDR must be a single IP address")
		}
	}
	var adminProxy netip.Addr
	if value := os.Getenv("JUDGE_ADMIN_PROXY_ADDR"); value != "" {
		adminProxy, err = netip.ParseAddr(value)
		if err != nil || adminProxy.Zone() != "" || adminProxy.Unmap() == trustedProxy.Unmap() {
			return errors.New("JUDGE_ADMIN_PROXY_ADDR must be a separate proxy IP address")
		}
	}
	limiter, err := ratelimit.Open(os.Getenv("REDIS_URL"))
	if err != nil {
		return fmt.Errorf("configure request limiter: %w", err)
	}
	defer limiter.Close()
	startup, stopStartup := context.WithTimeout(ctx, 5*time.Second)
	executionProfileID, err := profile.Resolve(startup, pool)
	stopStartup()
	if err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return err
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /metrics", httpapi.MetricsHandler(pool, executionProfileID))
	mux.HandleFunc("GET /health/ready", httpapi.ReadyHandler(pool, limiter.Ping))
	mux.HandleFunc("GET /topics", httpapi.TopicsHandler(pool))
	mux.HandleFunc("GET /topics/{slug}/tasks", httpapi.TopicTasksHandler(pool))
	mux.HandleFunc("GET /tasks/{slug}", httpapi.TaskHandler(pool))
	mux.HandleFunc("POST /submissions", httpapi.CreateSubmissionHandler(pool, executionProfileID, limiter))
	httpapi.RegisterSubmissionResults(mux, pool)
	httpapi.RegisterBookmarkRoutes(mux, pool)
	httpapi.RegisterProfileRoutes(mux, pool)
	httpapi.RegisterAdminRoutes(mux, pool, adminProxy)
	if err := httpapi.RegisterAccountRoutes(mux, pool, limiter, registration); err != nil {
		return fmt.Errorf("initialize accounts: %w", err)
	}

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := &http.Server{
		Addr:              addr,
		Handler:           httpapi.TrustClientAddress(http.NewCrossOriginProtection().Handler(mux), trustedProxy),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		IdleTimeout:       time.Minute,
	}

	serverErr := make(chan error, 1)
	slog.Info("starting API", "address", addr, "execution_profile_id", executionProfileID)
	go func() {
		serverErr <- server.ListenAndServe()
	}()
	select {
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve HTTP: %w", err)
	case <-ctx.Done():

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("shut down HTTP server: %w", err)
		}
		return nil
	}
}

func registrationFromEnv(getenv func(string) string) (*httpapi.RegistrationMail, error) {
	key, sender, codeSecret := getenv("BREVO_API_KEY"), getenv("BREVO_SENDER_EMAIL"), getenv("JUDGE_EMAIL_CODE_SECRET")
	if key == "" && sender == "" && codeSecret == "" {
		return nil, nil
	}
	mailer, err := brevo.New(key, sender, getenv("JUDGE_PUBLIC_HOST"))
	if err != nil {
		return nil, err
	}
	secret, err := hex.DecodeString(codeSecret)
	if err != nil || len(secret) != 32 {
		return nil, errors.New("JUDGE_EMAIL_CODE_SECRET must contain 32 bytes in hex")
	}
	return &httpapi.RegistrationMail{CodeKey: [32]byte(secret), SendCode: mailer.SendVerificationCode, SendPasswordReset: mailer.SendPasswordResetCode}, nil
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("API stopped", "error", err)
		os.Exit(1)
	}
}
