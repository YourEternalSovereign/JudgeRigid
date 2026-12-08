package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/testsupport"
)

func TestSubmissionHTTPWorkflow(t *testing.T) {
	f := testsupport.Database(t)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /submissions", CreateSubmissionHandler(f.Pool, f.ProfileID, nil))
	mux.HandleFunc("POST /unavailable", CreateSubmissionHandler(f.Pool, 0, nil))
	mux.HandleFunc("GET /health/ready", ReadyHandler(f.Pool, nil))
	mux.HandleFunc("GET /topics", TopicsHandler(f.Pool))
	mux.HandleFunc("GET /topics/{slug}/tasks", TopicTasksHandler(f.Pool))
	mux.HandleFunc("GET /tasks/{slug}", TaskHandler(f.Pool))
	RegisterSubmissionResults(mux, f.Pool)
	do := func(method, path, token, key, contentType, body string, want int) string {
		t.Helper()
		request := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			request.Header.Set("Authorization", "Bearer "+token)
		}
		if key != "" {
			request.Header.Set("Idempotency-Key", key)
		}
		request.Header.Set("Content-Type", contentType)
		result := httptest.NewRecorder()
		mux.ServeHTTP(result, request)
		if result.Code != want {
			t.Fatalf("%s %s: %d want %d: %s", method, path, result.Code, want, result.Body)
		}
		return result.Body.String()
	}
	const body = `{"task_slug":"sample","source_code":"int main() {}"}`
	const mime = "application/json"
	token := testsupport.Token
	do("POST", "/submissions", "", "1", mime, body, 401)
	do("POST", "/submissions", "expired", "1", mime, body, 401)
	do("POST", "/unavailable", token, "1", mime, body, 503)
	do("POST", "/submissions", token, "", mime, body, 400)
	do("POST", "/submissions", token, "1", "text/plain", body, 415)
	do("POST", "/submissions", token, "1", mime, "{", 400)
	do("POST", "/submissions", token, "1", mime, body+" {}", 400)
	do("POST", "/submissions", token, "1", mime, `{"task_slug":"sample","source_code":" "}`, 400)
	do("POST", "/submissions", token, "1", mime, `{"task_slug":"sample","source_code":"`+strings.Repeat("x", maxSourceBytes+1)+`"}`, 413)
	do("POST", "/submissions", token, "1", mime, strings.Repeat(" ", maxSubmissionBody+1), 413)
	do("POST", "/submissions", token, "1", mime, strings.Replace(body, "sample", "missing", 1), 404)
	first := do("POST", "/submissions", token, "1", mime, body, 202)
	if retry := do("POST", "/submissions", token, "1", mime, body, 202); retry != first {
		t.Fatalf("different receipt on retry: %s %s", first, retry)
	}
	do("POST", "/submissions", token, "1", mime, strings.Replace(body, "int", "void", 1), 409)
	var receipt postgres.SubmissionReceipt
	if err := json.Unmarshal([]byte(first), &receipt); err != nil || receipt.ID == "" {
		t.Fatalf("receipt: %s %v", first, err)
	}
	path := "/submissions/" + receipt.ID
	do("GET", path, token+"-other", "", "", "", 404)
	do("GET", "/submissions/malformed", token, "", "", "", 400)
	do("GET", "/submissions?before=bad", token, "", "", "", 400)
	if entries := do("GET", "/submissions", token, "", "", "", 200); !strings.Contains(entries, receipt.ID) {
		t.Fatalf("submission missing from history: %s", entries)
	}
	if entry := do("GET", path, token, "", "", "", 200); !strings.Contains(entry, `"status":"queued"`) {
		t.Fatalf("expected queued: %s", entry)
	}
	do("POST", path+"/cancel", token, "", "", "", 204)
	do("POST", path+"/cancel", token+"-other", "", "", "", 404)
	do("GET", "/health/ready", token, "", "", "", 204)
	do("GET", "/topics", "", "", "", "", 200)
	do("GET", "/topics/basic/tasks", "", "", "", "", 200)
	do("GET", "/topics/missing/tasks", "", "", "", "", 404)
	do("GET", "/tasks/sample", "", "", "", "", 200)
	do("GET", "/tasks/missing", "", "", "", "", 404)
	f.Pool.Close()
	do("GET", "/health/ready", "", "", "", "", 503)
	do("GET", "/topics", "", "", "", "", 500)
	do("GET", "/topics/basic/tasks", "", "", "", "", 500)
	do("GET", "/tasks/sample", "", "", "", "", 500)
	do("GET", path, token, "", "", "", 500)
}

func TestAccountAndSessionLifecycle(t *testing.T) {
	f := testsupport.Database(t)
	mux := http.NewServeMux()
	var code string
	mail := &RegistrationMail{CodeKey: [32]byte{1}, SendCode: func(_ context.Context, to, sentCode string) error {
		if (to != "student2@example.test" && to != "other@example.test") || !emailCodePattern.MatchString(sentCode) {
			t.Errorf("invalid registration mail to %q", to)
		}
		code = sentCode
		return nil
	}}
	if err := RegisterAccountRoutes(mux, f.Pool, nil, mail); err != nil {
		t.Fatal(err)
	}
	RegisterSubmissionResults(mux, f.Pool)
	RegisterBookmarkRoutes(mux, f.Pool)
	handler := http.NewCrossOriginProtection().Handler(mux)
	do := func(method, path, body, token string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
		}
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s: %d want %d: %s", method, path, res.Code, want, res.Body)
		}
		return res
	}
	var groupID int64
	if err := f.Pool.QueryRow(t.Context(), "insert into academic_groups (course, name, reviewer_id) values (1,'Test', $1) returning id", f.UserID).Scan(&groupID); err != nil {
		t.Fatal(err)
	}
	account := fmt.Sprintf(`{"username":"Student2","email":"student2@example.test","password":"correct-horse-battery","course":1,"group_id":%d}`, groupID)
	do("POST", "/accounts", strings.Replace(account, `"course":1`, `"course":2`, 1), "", 400)
	const login = `{"email":"STUDENT2@example.test","password":"correct-horse-battery"}`
	do("POST", "/accounts", strings.Replace(account, "student2@example.test", "invalid", 1), "", 400)
	started := do("POST", "/accounts", account, "", 202)
	var receipt registrationReceipt
	if err := json.Unmarshal(started.Body.Bytes(), &receipt); err != nil || !receipt.EmailSent || !validRegistrationID(receipt.ID) {
		t.Fatalf("registration receipt: %s %v", started.Body, err)
	}
	do("POST", "/sessions", login, "", 401)
	payload, err := json.Marshal(verificationRequest{ID: receipt.ID, Code: code})
	if err != nil {
		t.Fatal(err)
	}
	verified := do("POST", "/accounts/verification", string(payload), "", 201)
	if len(verified.Result().Cookies()) != 1 {
		t.Fatal("verification did not issue a session")
	}
	do("POST", "/accounts/verification", string(payload), "", 410)
	do("POST", "/accounts", account, "", 409)
	alternateCase := strings.NewReplacer("Student2", "STUDENT2", "student2@example.test", "other@example.test").Replace(account)
	do("POST", "/accounts", alternateCase, "", 202)
	do("POST", "/sessions", strings.Replace(login, "correct", "incorrect", 1), "", 401)
	do("POST", "/sessions", strings.Replace(login, "STUDENT2", "nonexistent", 1), "", 401)
	response := do("POST", "/sessions", login, "", 201)
	var session map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &session); err != nil || session["username"] != "Student2" || session["token"] != nil ||
		response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("login session: %s %v", response.Body, err)
	}
	cookies := response.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != sessionCookieName || !cookies[0].HttpOnly || !cookies[0].Secure ||
		cookies[0].SameSite != http.SameSiteStrictMode || cookies[0].Path != "/" || cookies[0].Domain != "" {
		t.Fatalf("session cookie: %v", cookies)
	}
	token := cookies[0].Value
	do("GET", "/sessions/current", "", token, 200)
	do("GET", "/submissions", "", token, 200)
	do("PUT", "/bookmarks/sample", "", token, 204)
	do("PUT", "/bookmarks/sample", "", token, 204)
	if listed := do("GET", "/bookmarks", "", token, 200).Body.String(); strings.Count(listed, `"slug":"sample"`) != 1 {
		t.Fatalf("bookmarks: %s", listed)
	}
	req := httptest.NewRequest("DELETE", "/bookmarks/sample", nil)
	req.AddCookie(cookies[0])
	req.Header.Set("Origin", "https://unrelated.invalid")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	crossOrigin := httptest.NewRecorder()
	handler.ServeHTTP(crossOrigin, req)
	if crossOrigin.Code != 403 {
		t.Fatalf("cross-origin mutation: %d", crossOrigin.Code)
	}
	do("DELETE", "/bookmarks/sample", "", token, 204)
	do("PUT", "/bookmarks/missing", "", token, 404)
	replacement := do("POST", "/sessions", login, token, 201).Result().Cookies()[0].Value
	do("GET", "/sessions/current", "", token, 401)
	otherDevice := do("POST", "/sessions", login, "", 201).Result().Cookies()[0].Value
	do("DELETE", "/sessions/current", "", "", 401)
	do("DELETE", "/sessions/current", "", replacement, 204)
	do("GET", "/submissions", "", replacement, 401)
	thirdDevice := do("POST", "/sessions", login, "", 201).Result().Cookies()[0].Value
	do("DELETE", "/sessions", "", thirdDevice, 204)
	do("GET", "/sessions/current", "", otherDevice, 401)
}

func TestAccountValidationAndOverload(t *testing.T) {
	slots := make(chan struct{}, 1)
	slots <- struct{}{}
	handler := accountHandler(slots, nil)
	for _, tc := range []struct {
		contentType, body string
		want              int
	}{
		{"text/plain", "{}", 415},
		{"application/json", `{"username":"?","password":"some-long-passphrase"}`, 400},
		{"application/json", `{"username":"anyname","password":"short"}`, 400},
		{"application/json", `{"username":"anyname","password":"some-long-passphrase"} {}`, 400},
		{"application/json", `{"username":"anyname","password":"some-long-passphrase"}`, 429},
	} {
		request := httptest.NewRequest("POST", "/sessions", strings.NewReader(tc.body))
		request.Header.Set("Content-Type", tc.contentType)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != tc.want {
			t.Fatalf("%s: %d want %d", tc.body, response.Code, tc.want)
		}
	}
}

type failedResponse struct{ *httptest.ResponseRecorder }

func (failedResponse) Write([]byte) (int, error) {
	return 0, errors.New("client disconnected")
}

func TestResponseAndDatabaseFailures(t *testing.T) {
	f := testsupport.Database(t)
	mux := http.NewServeMux()
	if err := RegisterAccountRoutes(mux, f.Pool, nil, &RegistrationMail{}); err != nil {
		t.Fatal(err)
	}
	mux.HandleFunc("POST /submissions", CreateSubmissionHandler(f.Pool, f.ProfileID, nil))
	mux.HandleFunc("POST /bad-profile", CreateSubmissionHandler(f.Pool, -1, nil))
	mux.HandleFunc("GET /topics", TopicsHandler(f.Pool))
	mux.HandleFunc("GET /topics/{slug}/tasks", TopicTasksHandler(f.Pool))
	mux.HandleFunc("GET /tasks/{slug}", TaskHandler(f.Pool))
	RegisterSubmissionResults(mux, f.Pool)
	mux.HandleFunc("GET /status-error", func(w http.ResponseWriter, r *http.Request) {
		withSubmissionUser(w, r, f.Pool, func(context.Context, int64) (any, error) {
			return nil, errors.New("database disconnected")
		})
	})
	mux.HandleFunc("GET /status-conflict", func(w http.ResponseWriter, r *http.Request) {
		withSubmissionUser(w, r, f.Pool, func(context.Context, int64) (any, error) {
			return nil, postgres.ErrSubmissionTerminal
		})
	})
	const body = `{"task_slug":"sample","source_code":"int main(){}"}`
	request := func(method, path, data string) *http.Request {
		r := httptest.NewRequest(method, path, strings.NewReader(data))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", "Bearer "+testsupport.Token)
		r.Header.Set("Idempotency-Key", "http-disconnect-test")
		return r
	}
	cases := []struct {
		method, path, body string
		status             int
	}{
		{"POST", "/bad-profile", body, 500},
		{"GET", "/status-error", "", 500},
		{"GET", "/status-conflict", "", 409},
		{"POST", "/submissions/invalid/cancel", "", 400},
	}
	for _, tc := range cases {
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, request(tc.method, tc.path, tc.body))
		if res.Code != tc.status {
			t.Fatalf("%s: %d want %d", tc.path, res.Code, tc.status)
		}
	}
	for _, route := range []string{"/topics", "/topics/basic/tasks", "/tasks/sample", "/submissions"} {
		mux.ServeHTTP(failedResponse{httptest.NewRecorder()}, request("GET", route, ""))
	}
	mux.ServeHTTP(failedResponse{httptest.NewRecorder()}, request("POST", "/submissions", body))

	f.Pool.Close()
	for _, route := range []struct{ method, path, body string }{
		{"POST", "/accounts", `{"username":"newaccount","email":"new@example.test","password":"valid-passphrase","course":1,"group_id":1}`},
		{"POST", "/sessions", `{"email":"new@example.test","password":"valid-passphrase"}`},
		{"DELETE", "/sessions/current", ""},
	} {
		res := httptest.NewRecorder()
		mux.ServeHTTP(res, request(route.method, route.path, route.body))
		if res.Code != 500 {
			t.Fatalf("%s: %d want 500", route.path, res.Code)
		}
	}
}
