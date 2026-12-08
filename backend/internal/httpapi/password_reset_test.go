package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/testsupport"
	"golang.org/x/crypto/bcrypt"
)

func TestPasswordResetReplacesCredentialsAndRevokesSessions(t *testing.T) {
	f := testsupport.Database(t)
	const email = "reset@example.test"
	const oldPassword = "previous-password"
	const newPassword = "replacement-password"
	hash, err := bcrypt.GenerateFromPassword([]byte(oldPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Pool.Exec(t.Context(), "update users set email = $1, password_hash = $2, email_verified_at = now() where id = $3", email, string(hash), f.UserID); err != nil {
		t.Fatal(err)
	}

	type message struct{ recipient, code string }
	delivered := make(chan message, 2)
	mux := http.NewServeMux()
	mail := &RegistrationMail{SendPasswordReset: func(_ context.Context, recipient, code string) error {
		delivered <- message{recipient, code}
		return nil
	}}
	if err := RegisterAccountRoutes(mux, f.Pool, nil, mail); err != nil {
		t.Fatal(err)
	}
	request := func(method, path string, input any, cookie *http.Cookie, status int) *httptest.ResponseRecorder {
		t.Helper()
		wire, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(method, path, bytes.NewReader(wire))
		r.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, status, w.Body)
		}
		return w
	}
	login := func(password string, status int) *httptest.ResponseRecorder {
		t.Helper()
		return request(http.MethodPost, "/sessions", loginRequest{Email: email, Password: password}, nil, status)
	}
	oldSession := login(oldPassword, http.StatusCreated).Result().Cookies()[0]
	request(http.MethodGet, "/sessions/current", nil, oldSession, http.StatusOK)

	start := func(recipient string) string {
		t.Helper()
		body := request(http.MethodPost, "/accounts/password-reset", passwordResetStart{Email: recipient}, nil, http.StatusAccepted)
		var receipt struct {
			ID        string    `json:"id"`
			ExpiresAt time.Time `json:"expires_at"`
		}
		if err := json.Unmarshal(body.Body.Bytes(), &receipt); err != nil || receipt.ID == "" || receipt.ExpiresAt.Before(time.Now()) {
			t.Fatalf("invalid receipt: %s, %v", body.Body, err)
		}
		return receipt.ID
	}
	start("unknown@example.test")
	resetID := start(email)

	var code string
	select {
	case msg := <-delivered:
		if msg.recipient != email {
			t.Fatalf("unexpected recipient: %s", msg.recipient)
		}
		code = msg.code
	case <-time.After(5 * time.Second):
		t.Fatal("reset email was not queued")
	}
	wrongCode := "000000"
	if wrongCode == code {
		wrongCode = "111111"
	}
	finish := func(value string, status int) {
		t.Helper()
		request(http.MethodPost, "/accounts/password-reset/complete", passwordResetFinish{ID: resetID, Code: value, Password: newPassword}, nil, status)
	}
	finish(wrongCode, http.StatusUnprocessableEntity)
	finish(code, http.StatusNoContent)
	finish(code, http.StatusUnprocessableEntity)
	request(http.MethodGet, "/sessions/current", nil, oldSession, http.StatusUnauthorized)
	login(oldPassword, http.StatusUnauthorized)
	login(newPassword, http.StatusCreated)
}
