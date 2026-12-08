package brevo

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"
)

const endpoint = "https://api.brevo.com/v3/smtp/email"

//go:embed verification.html
var verificationHTML string

var verificationTemplate = template.Must(template.New("verification").Parse(verificationHTML))

type Sender struct {
	key    string
	email  string
	site   string
	client *http.Client
}

func New(key, email, publicHost string) (*Sender, error) {
	address, err := mail.ParseAddress(email)
	if strings.TrimSpace(key) == "" || err != nil || address.Address != email {
		return nil, errors.New("configure BREVO_API_KEY and a valid BREVO_SENDER_EMAIL")
	}
	var site string
	if publicHost != "" {
		origin, err := url.Parse("https://" + publicHost)
		if err != nil || origin.Host != publicHost || origin.Hostname() == "" {
			return nil, errors.New("JUDGE_PUBLIC_HOST must be a hostname without a URL scheme or path")
		}
		site = origin.String()
	}
	return &Sender{key: key, email: email, site: site, client: &http.Client{
		Timeout:       4 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}, nil
}

type address struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

func (s *Sender) SendVerificationCode(ctx context.Context, recipient, code string) error {
	return s.sendCode(ctx, recipient, code, false)
}

func (s *Sender) SendPasswordResetCode(ctx context.Context, recipient, code string) error {
	return s.sendCode(ctx, recipient, code, true)
}

func (s *Sender) sendCode(ctx context.Context, recipient, code string, reset bool) error {
	if len(code) != 6 || strings.Trim(code, "0123456789") != "" {
		return errors.New("verification code must have six digits")
	}
	var html bytes.Buffer
	content := struct {
		Code, First, Last, Site string
		Reset                   bool
	}{code, code[:3], code[3:], s.site, reset}
	subject := "Код подтверждения JudgeRigid"
	if reset {
		subject = "Код восстановления пароля JudgeRigid"
	}
	if err := verificationTemplate.Execute(&html, content); err != nil {
		return fmt.Errorf("render verification email: %w", err)
	}
	message := struct {
		Sender  address   `json:"sender"`
		To      []address `json:"to"`
		Subject string    `json:"subject"`
		HTML    string    `json:"htmlContent"`
	}{
		Sender:  address{Email: s.email, Name: "JudgeRigid"},
		To:      []address{{Email: recipient}},
		Subject: subject,
		HTML:    html.String(),
	}
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("api-key", s.key)
	response, err := s.client.Do(request)
	if err != nil {
		// Provider diagnostics can include request or recipient information.
		return errors.New("Brevo request failed")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		return fmt.Errorf("Brevo refused transactional email (HTTP %d)", response.StatusCode)
	}
	return nil
}
