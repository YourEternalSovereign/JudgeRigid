package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/testsupport"
)

func TestEmailVerificationRetryAndConcurrency(t *testing.T) {
	f := testsupport.Database(t)
	var groupID int64
	if err := f.Pool.QueryRow(t.Context(), "insert into academic_groups (course, name, reviewer_id) values (1,'Test', $1) returning id", f.UserID).Scan(&groupID); err != nil {
		t.Fatal(err)
	}
	router := http.NewServeMux()
	var currentCode string
	var sends int
	mail := &RegistrationMail{
		CodeKey: [32]byte{4},
		SendCode: func(_ context.Context, recipient, code string) error {
			if recipient != "new@example.test" {
				t.Errorf("unexpected mail recipient %q", recipient)
			}
			currentCode = code
			sends++
			if sends == 1 {
				return errors.New("temporary test delivery failure")
			}
			return nil
		},
	}
	if err := RegisterAccountRoutes(router, f.Pool, nil, mail); err != nil {
		t.Fatal(err)
	}
	post := func(path string, payload any) *httptest.ResponseRecorder {
		t.Helper()
		body, err := json.Marshal(payload)
		if err != nil {
			t.Error(err)
		}
		req := httptest.NewRequest("POST", path, strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	receipt := func(response *httptest.ResponseRecorder, sent bool) registrationReceipt {
		t.Helper()
		var result registrationReceipt
		err := json.Unmarshal(response.Body.Bytes(), &result)
		if response.Code != 202 || err != nil || result.EmailSent != sent || !validRegistrationID(result.ID) ||
			strings.Contains(response.Body.String(), "\"code\":") || len(response.Result().Cookies()) != 0 {
			t.Fatalf("response %d %s: %v", response.Code, response.Body, err)
		}
		return result
	}
	started := receipt(post("/accounts", accountRequest{Username: "one", Email: "new@example.test", Password: "correct-horse-battery", Course: 1, GroupID: groupID}), false)
	resend := resendRequest{ID: started.ID}
	if limited := post("/accounts/verification/resend", resend); limited.Code != 429 || limited.Header().Get("Retry-After") == "" {
		t.Fatalf("expected resend cooldown, got %d", limited.Code)
	}

	hash := sha256.Sum256([]byte(started.ID))
	if _, err := f.Pool.Exec(t.Context(), "update pending_registrations set code_expires_at = now() where challenge_hash = $1", hash[:]); err != nil {
		t.Fatal(err)
	}
	verify := func(code string) *httptest.ResponseRecorder {
		return post("/accounts/verification", verificationRequest{ID: started.ID, Code: code})
	}
	if w := verify(currentCode); w.Code != 422 {
		t.Fatalf("expired code accepted: %d", w.Code)
	}
	allowResend := func() {
		t.Helper()
		if _, err := f.Pool.Exec(t.Context(), "update pending_registrations set resend_at = now() where challenge_hash = $1", hash[:]); err != nil {
			t.Fatal(err)
		}
	}
	allowResend()
	receipt(post("/accounts/verification/resend", resend), true)
	wrongCode := "000000"
	if currentCode == wrongCode {
		wrongCode = "000001"
	}
	for range 5 {
		if w := verify(wrongCode); w.Code != 422 {
			t.Fatalf("wrong code accepted: %d", w.Code)
		}
	}
	if w := verify(currentCode); w.Code != 422 {
		t.Fatalf("attempt limit ignored: %d", w.Code)
	}

	allowResend()
	receipt(post("/accounts/verification/resend", resend), true)
	var wg sync.WaitGroup
	statuses := make([]int, 2)
	for i := range statuses {
		wg.Go(func() {
			w := verify(currentCode)
			statuses[i] = w.Code
			if w.Code == 201 && len(w.Result().Cookies()) != 1 {
				t.Error("verification must send a session cookie")
			}
		})
	}
	wg.Wait()
	slices.Sort(statuses)
	if !slices.Equal(statuses, []int{201, 410}) {
		t.Fatalf("concurrent verification: %v", statuses)
	}
	var verified bool
	if err := f.Pool.QueryRow(t.Context(), "select email_verified_at is not null from users where email = 'new@example.test'").Scan(&verified); err != nil || !verified {
		t.Fatalf("email was not marked verified: %v", err)
	}
	login := post("/sessions", loginRequest{Email: "NEW@example.test", Password: "correct-horse-battery"})
	var account struct {
		UserID   int64  `json:"user_id"`
		Username string `json:"username"`
	}
	if login.Code != 201 || json.Unmarshal(login.Body.Bytes(), &account) != nil || account.Username != "one" ||
		account.UserID == 0 || account.UserID == f.UserID {
		t.Fatalf("login should select the new account by email: %d %s", login.Code, login.Body)
	}
	response := post("/accounts", accountRequest{Username: "unique", Email: "NEW@example.test", Password: "correct-horse-battery", Course: 1, GroupID: groupID})
	if response.Code != 409 {
		t.Fatalf("a duplicate email was accepted: %d", response.Code)
	}
}
