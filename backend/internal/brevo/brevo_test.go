package brevo

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestSendVerificationCode(t *testing.T) {
	sender, err := New("test-key", "judge@example.test", "igeu-judge.ru")
	if err != nil {
		t.Fatal(err)
	}
	for _, status := range []int{201, 401, 429, 503} {
		sender.client.Transport = transportFunc(func(req *http.Request) (*http.Response, error) {
			if req.URL.String() != endpoint || req.Method != http.MethodPost || req.Header.Get("api-key") != "test-key" ||
				req.Header.Get("Content-Type") != "application/json" {
				t.Fatalf("invalid provider request: %s %s", req.Method, req.URL)
			}
			var payload struct {
				Sender  address
				To      []address
				Subject string
				HTML    string `json:"htmlContent"`
			}
			if err := json.NewDecoder(req.Body).Decode(&payload); err != nil ||
				payload.Sender.Email != "judge@example.test" || len(payload.To) != 1 ||
				payload.To[0].Email != "student@example.test" || !strings.Contains(payload.HTML, `aria-label="001234"`) ||
				!strings.Contains(payload.HTML, `>001</span><span>234</span>`) ||
				!strings.Contains(payload.HTML, `href="https://igeu-judge.ru"`) ||
				strings.Contains(payload.Subject, "001234") {
				t.Fatalf("invalid verification message: %v", err)
			}
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("provider diagnostic test-key"))}, nil
		})
		err := sender.SendVerificationCode(t.Context(), "student@example.test", "001234")
		if (err == nil) != (status == 201) || err != nil && strings.Contains(err.Error(), "test-key") {
			t.Fatalf("status %d returned %v", status, err)
		}
	}
}

func TestVerificationWithoutPublicHost(t *testing.T) {
	sender, err := New("test-key", "judge@example.test", "")
	if err != nil {
		t.Fatal(err)
	}
	sender.client.Transport = transportFunc(func(req *http.Request) (*http.Response, error) {
		var message struct {
			HTML string `json:"htmlContent"`
		}
		if err := json.NewDecoder(req.Body).Decode(&message); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(message.HTML, "href=") || !strings.Contains(message.HTML, "012345") {
			t.Fatal("expected a copyable code without a link")
		}
		return &http.Response{StatusCode: 201, Body: http.NoBody}, nil
	})
	if err := sender.SendVerificationCode(t.Context(), "student@example.test", "012345"); err != nil {
		t.Fatal(err)
	}
}
