package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/httpapi"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/judge"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/testsupport"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/twmb/franz-go/pkg/kgo"
)

func TestReadWorkerConfig(t *testing.T) {
	valid := map[string]string{
		"JUDGE_EXECUTION_PROFILE_ID": "2",
		"JUDGE_NSJAIL_PATH":          "/bin/nsjail",
		"JUDGE_COMPILE_PROFILE":      "/etc/compile.cfg",
		"JUDGE_CHECKER_PATH":         "/bin/checker",
		"JUDGE_WORKSPACE":            "/tmp/judge",
		"JUDGE_CGROUP_ROOT":          "/sys/fs/cgroup/worker",
		"KAFKA_BROKERS":              "first:9092, second:9092",
		"KAFKA_SUBMISSIONS_TOPIC":    "judge.submissions",
	}
	read := func(key string) string { return valid[key] }
	cfg, err := readConfig(read)
	if err != nil || cfg.slots != 1 || cfg.profile.ID != 2 || len(cfg.brokers) != 2 {
		t.Fatalf("config: %+v %v", cfg, err)
	}
	for _, key := range []string{"JUDGE_EXECUTION_PROFILE_ID", "JUDGE_WORKER_SLOTS",
		"JUDGE_WORKSPACE", "JUDGE_CGROUP_ROOT", "KAFKA_BROKERS"} {
		t.Run(key, func(t *testing.T) {
			_, err := readConfig(func(other string) string {
				if key == other {
					if strings.HasPrefix(key, "KAFKA") {
						return ""
					}
					return "invalid"
				}
				return read(other)
			})
			if err == nil {
				t.Fatal("invalid worker config was accepted")
			}
		})
	}
}

func TestDelegatedRoot(t *testing.T) {
	dir, err := delegatedRoot("0::/system.slice/judge.service/supervisor\n")
	if err != nil || dir != "/sys/fs/cgroup/system.slice/judge.service" {
		t.Fatalf("delegation: %s %v", dir, err)
	}
	if _, err := delegatedRoot("0::/"); err == nil {
		t.Fatal("accepted host cgroup root")
	}
}

func TestSubmissionThroughKafkaAndRealNsJail(t *testing.T) {
	cgroup, nsjail := os.Getenv("JUDGE_TEST_CGROUP_ROOT"), os.Getenv("JUDGE_TEST_NSJAIL")
	brokers := os.Getenv("JUDGE_TEST_KAFKA_BROKERS")
	if cgroup == "" || nsjail == "" || brokers == "" {
		t.Skip("Linux cgroup, NsJail, and Kafka are required")
	}
	fixture := testsupport.Database(t)
	topic := testsupport.KafkaTopic(t, brokers)
	workspace := t.TempDir()
	checker := filepath.Join(workspace, "checker")
	if output, err := exec.Command("c++", "-std=c++23", "-static", "../../checkers/alic_iotest_v1/main.cpp", "-o", checker).CombinedOutput(); err != nil {
		t.Fatalf("compile checker: %v %s", err, output)
	}
	profile, err := filepath.Abs("../../internal/sandbox/profiles/cpp_compile.cfg")
	if err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /submissions", httpapi.CreateSubmissionHandler(fixture.Pool, fixture.ProfileID, nil))
	httpapi.RegisterSubmissionResults(mux, fixture.Pool)
	call := func(method, path, body, key string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+testsupport.Token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", key)
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, req)
		return res
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cfg := config{profile: postgres.ExecutionProfile{ID: fixture.ProfileID}, slots: 2, cgroup: cgroup, brokers: strings.Fields(brokers), topic: topic,
		paths: judge.Runner{NsJailPath: nsjail, ProfilePath: profile, CheckerPath: checker, Workspace: workspace}}
	data, err := os.ReadFile("/proc/self/cgroup")
	if err != nil {
		t.Fatal(err)
	}
	if delegated, err := delegatedRoot(string(data)); err == nil && delegated == filepath.Clean(cgroup) {
		// Use the same automatic cgroup discovery as the deployed systemd service.
		cfg.cgroup = ""
	}
	done := make(chan error, 1)
	go func() { done <- run(ctx, cfg, fixture.DSN) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})

	req := call("POST", "/submissions", `{"task_slug":"sample","source_code":"#include <cstdio>\nint main(){std::printf(\"abc\");}"}`, "worker-e2e")
	if req.Code != 202 {
		t.Fatalf("create submission: %d %s", req.Code, req.Body)
	}
	var receipt postgres.SubmissionReceipt
	if err := json.Unmarshal(req.Body.Bytes(), &receipt); err != nil {
		t.Fatal(err)
	}
	producer, err := kgo.NewClient(kgo.SeedBrokers(strings.Fields(brokers)...))
	if err != nil {
		t.Fatal(err)
	}
	defer producer.Close()
	produce := func(ctx context.Context, e postgres.SubmissionEvent) error {
		return producer.ProduceSync(ctx, &kgo.Record{Topic: topic, Key: []byte(e.SubmissionID), Value: e.Payload, Headers: []kgo.RecordHeader{
			{Key: "event_id", Value: []byte(e.ID)}, {Key: "event_type", Value: []byte(e.Type)}, {Key: "schema_version", Value: []byte("1")},
		}}).FirstErr()
	}
	_, sent, err := postgres.PublishNextSubmissionEvent(ctx, fixture.Pool, produce)
	if err != nil || !sent {
		t.Fatalf("publish: %t %v", sent, err)
	}
	for ctx.Err() == nil {
		res := call("GET", "/submissions/"+receipt.ID, "", "")
		var result postgres.SubmissionResult
		if err := json.Unmarshal(res.Body.Bytes(), &result); err != nil || res.Code != 200 {
			t.Fatalf("read submission: %d %s %v", res.Code, res.Body, err)
		}
		if result.Status == "failed" {
			t.Fatal("submission failed due to infrastructure errors")
		}
		if result.Status == "finished" {
			if result.Verdict == nil || *result.Verdict != "accepted" || len(result.Tests) != 1 || result.Tests[0].PeakMemoryBytes == nil {
				t.Fatalf("verdict: %+v", result)
			}
			testWorkerCancelsRunningSolution(t, fixture, call, produce, cgroup)
			return
		}
		time.Sleep(80 * time.Millisecond)
	}
	t.Fatal("submission did not produce a verdict")
}

func testWorkerCancelsRunningSolution(t *testing.T, f testsupport.Fixture,
	call func(string, string, string, string) *httptest.ResponseRecorder,
	publish func(context.Context, postgres.SubmissionEvent) error, cgroup string,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if _, err := f.Pool.Exec(ctx, "update task_versions set time_limit_ms=5000 where id=$1", f.VersionID); err != nil {
		t.Fatal(err)
	}
	response := call("POST", "/submissions", `{"task_slug":"sample","source_code":"int main(){for(;;) asm volatile(\"\");}"}`, "worker-cancel")
	var receipt postgres.SubmissionReceipt
	if err := json.Unmarshal(response.Body.Bytes(), &receipt); response.Code != http.StatusAccepted || err != nil {
		t.Fatalf("create cancellation candidate: %d %s %v", response.Code, response.Body, err)
	}
	if _, sent, err := postgres.PublishNextSubmissionEvent(ctx, f.Pool, publish); err != nil || !sent {
		t.Fatalf("publish cancellation candidate: %t %v", sent, err)
	}
	waitForScope := func(present bool) {
		t.Helper()
		for ctx.Err() == nil {
			dirs, err := os.ReadDir(cgroup)
			if err != nil {
				t.Fatal(err)
			}
			active := false
			for _, dir := range dirs {
				active = active || (dir.IsDir() && strings.HasPrefix(dir.Name(), "judgerigid-"))
			}
			if active == present {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("scope present did not become %t", present)
	}
	for ctx.Err() == nil {
		response = call("GET", "/submissions/"+receipt.ID, "", "")
		if strings.Contains(response.Body.String(), `"phase":"testing"`) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if ctx.Err() != nil {
		t.Fatalf("test execution never started: %s", response.Body)
	}
	waitForScope(true)
	response = call("POST", "/submissions/"+receipt.ID+"/cancel", "", "")
	if response.Code != http.StatusNoContent {
		t.Fatalf("cancel: %d %s", response.Code, response.Body)
	}
	waitForScope(false)
	response = call("GET", "/submissions/"+receipt.ID, "", "")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"status":"cancelled"`) {
		t.Fatalf("cancelled result: %d %s", response.Code, response.Body)
	}
}

func TestWorkerFailsClosedOnStartup(t *testing.T) {
	cfg := config{cgroup: "/missing-cgroup", paths: judge.Runner{NsJailPath: "/missing-nsjail"}}
	if err := run(t.Context(), cfg, ""); err == nil {
		t.Fatal("worker accepted missing NsJail binary")
	}
	p := filepath.Join(t.TempDir(), "fake-executable")
	if err := os.WriteFile(p, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg.paths.NsJailPath = p
	if err := run(t.Context(), cfg, ""); err == nil {
		t.Fatal("worker accepted non-executable NsJail")
	}
	if err := os.Chmod(p, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg.paths.ProfilePath, cfg.paths.CheckerPath = p, p
	if err := run(t.Context(), cfg, ""); err == nil || !strings.Contains(err.Error(), "initialize sandbox") {
		t.Fatalf("worker accepted missing cgroup: %v", err)
	}
}

func TestWorkerSchedulesRetryAfterTaskLoadFailure(t *testing.T) {
	f := testsupport.Database(t)
	receipt, err := postgres.CreateSubmission(t.Context(), f.Pool, postgres.CreateSubmissionParams{
		UserID: f.UserID, ExecutionProfileID: f.ProfileID, TaskSlug: "sample", SourceCode: "int main(){}", IdempotencyKey: "infra",
	})
	if err != nil {
		t.Fatal(err)
	}
	var eventID, submissionID pgtype.UUID
	if err := f.Pool.QueryRow(t.Context(), "select id, submission_id from outbox_events").Scan(&eventID, &submissionID); err != nil {
		t.Fatal(err)
	}
	if err := postgres.DispatchSubmission(t.Context(), f.Pool, "worker-test", eventID, submissionID); err != nil {
		t.Fatal(err)
	}
	attempt, err := postgres.ClaimSubmission(t.Context(), f.Pool, "worker-test", f.ProfileID)
	if err != nil {
		t.Fatal(err)
	}
	attempt.TaskVersionID = -1
	runAttempt(t.Context(), f.Pool, judge.Runner{}, attempt)
	var status, reason string
	if err := f.Pool.QueryRow(t.Context(), `select s.status, a.error_code from submissions s
		join submission_attempts a on a.id=s.current_attempt_id where s.id=$1::uuid`, receipt.ID).Scan(&status, &reason); err != nil ||
		status != "queued" || reason != "judge_infrastructure" {
		t.Fatalf("retry not saved: %q %q %v", status, reason, err)
	}
}

func TestWorkerValidatesDatabaseAndExecutionProfile(t *testing.T) {
	cgroup, nsjail := os.Getenv("JUDGE_TEST_CGROUP_ROOT"), os.Getenv("JUDGE_TEST_NSJAIL")
	if cgroup == "" || nsjail == "" {
		t.Skip("requires a dedicated cgroup and NsJail")
	}
	f := testsupport.Database(t)
	cfg := config{profile: postgres.ExecutionProfile{ID: -1}, cgroup: cgroup,
		paths: judge.Runner{NsJailPath: nsjail, CheckerPath: "/bin/true"}}
	cfg.paths.ProfilePath = filepath.Join(t.TempDir(), "compile.cfg")
	if err := os.WriteFile(cfg.paths.ProfilePath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(t.Context(), cfg, ""); err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("missing database: %v", err)
	}
	if err := run(t.Context(), cfg, f.DSN); err == nil || !strings.Contains(err.Error(), "execution profile") {
		t.Fatalf("unknown execution profile: %v", err)
	}
}
