package httpapi

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"testing"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/testsupport"
)

func TestStaffCertificateAndGroupScope(t *testing.T) {
	f := testsupport.Database(t)
	ctx := t.Context()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cert := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, pub, key)
	if err != nil {
		t.Fatal(err)
	}
	fingerprint := sha256.Sum256(der)
	if _, err := f.Pool.Exec(ctx, "insert into staff_certificates values ($1,$2,null)", fingerprint[:], f.UserID); err != nil {
		t.Fatal(err)
	}
	var groupID, otherGroupID int64
	for _, entry := range []struct {
		reviewer int64
		name     string
		id       *int64
	}{{f.UserID, "One", &groupID}, {f.OtherUserID, "Two", &otherGroupID}} {
		if err := f.Pool.QueryRow(ctx, `insert into academic_groups (course, name, reviewer_id) values (1,$1,$2) returning id`, entry.name, entry.reviewer).Scan(entry.id); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Pool.Exec(ctx, "update users set group_id = $1 where id = $2", *entry.id, entry.reviewer); err != nil {
			t.Fatal(err)
		}
	}
	submit := func(id int64) postgres.SubmissionReceipt {
		t.Helper()
		rec, err := postgres.CreateSubmission(ctx, f.Pool, postgres.CreateSubmissionParams{
			UserID: id, ExecutionProfileID: f.ProfileID, TaskSlug: "sample", SourceCode: "int main() {}", IdempotencyKey: "isolation",
		})
		if err != nil {
			t.Fatal(err)
		}
		return rec
	}
	own, other := submit(f.UserID), submit(f.OtherUserID)
	mux := http.NewServeMux()
	proxy := netip.MustParseAddr("192.0.2.4")
	RegisterAdminRoutes(mux, f.Pool, proxy)
	request := func(method, path, token string, trusted bool, input any, expected int) []byte {
		t.Helper()
		var body []byte
		if input != nil {
			var err error
			body, err = json.Marshal(input)
			if err != nil {
				t.Fatal(err)
			}
		}
		r := httptest.NewRequest(method, path, bytes.NewReader(body))
		if trusted {
			r.RemoteAddr = "192.0.2.4:1234"
		}
		r.Header.Set("X-Judge-Client-Certificate", url.PathEscape(string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))))
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != expected {
			t.Fatalf("%s %s got %d want %d: %s", method, path, w.Code, expected, w.Body)
		}
		return w.Body.Bytes()
	}
	request("GET", "/admin/me", testsupport.Token, false, nil, 403)
	request("GET", "/admin/me", "", true, nil, 401)
	request("GET", "/admin/me", testsupport.Token+"-other", true, nil, 403)
	body := request("GET", "/admin/submissions", testsupport.Token, true, nil, 200)
	if !bytes.Contains(body, []byte(own.ID)) || bytes.Contains(body, []byte(other.ID)) {
		t.Fatal("group journal scope failed")
	}
	membersPath := fmt.Sprintf("/admin/groups/%d/members", groupID)
	members := request("GET", membersPath, testsupport.Token, true, nil, 200)
	if !bytes.Contains(members, []byte(`"username":"one"`)) || bytes.Contains(members, []byte(`"username":"two"`)) ||
		!bytes.Contains(members, []byte(`"submissions":1`)) {
		t.Fatalf("unexpected group roster: %s", members)
	}
	request("GET", fmt.Sprintf("/admin/groups/%d/members", otherGroupID), testsupport.Token, true, nil, 404)
	filtered := request("GET", fmt.Sprintf("/admin/submissions?group=%d&topic=basic&category=pending", groupID), testsupport.Token, true, nil, 200)
	if !bytes.Contains(filtered, []byte(own.ID)) || bytes.Contains(filtered, []byte(other.ID)) {
		t.Fatalf("unexpected journal rows: %s", filtered)
	}
	filtered = request("GET", "/admin/submissions?category=accepted", testsupport.Token, true, nil, 200)
	if !bytes.Equal(bytes.TrimSpace(filtered), []byte("[]")) {
		t.Fatalf("unexpected accepted rows: %s", filtered)
	}

	request("GET", "/admin/submissions/"+own.ID, testsupport.Token, true, nil, 200)
	request("GET", "/admin/submissions/"+other.ID, testsupport.Token, true, nil, 404)
	request("PUT", "/admin/groups", testsupport.Token, true, nil, 403)
	request("GET", "/admin/certificates", testsupport.Token, true, nil, 403)

	if _, err := f.Pool.Exec(ctx, `
		insert into users (username, email, password_hash, email_verified_at)
		values ('NewMember', 'member@example.test', 'n/a', now())
	`); err != nil {
		t.Fatal(err)
	}
	member := map[string]any{"email": "member@example.test"}
	request("PUT", fmt.Sprintf("/admin/groups/%d/members", otherGroupID), testsupport.Token, true, member, 403)
	request("PUT", membersPath, testsupport.Token, true, member, 204)
	if body := request("GET", membersPath, testsupport.Token, true, nil, 200); !bytes.Contains(body, []byte("member@example.test")) {
		t.Fatalf("added member missing: %s", body)
	}
	member["remove"] = true
	request("PUT", membersPath, testsupport.Token, true, member, 204)
	if body := request("GET", membersPath, testsupport.Token, true, nil, 200); bytes.Contains(body, []byte("member@example.test")) {
		t.Fatalf("removed member still present: %s", body)
	}
	groupAudit := fmt.Sprintf("/admin/audit?group=%d", groupID)
	body = request("GET", groupAudit, testsupport.Token, true, nil, 200)
	for _, action := range []string{"member_add", "member_remove"} {
		if !bytes.Contains(body, []byte(action)) {
			t.Fatalf("missing %s in group audit: %s", action, body)
		}
	}
	request("GET", fmt.Sprintf("/admin/audit?group=%d", otherGroupID), testsupport.Token, true, nil, 403)
	request("GET", "/admin/audit", testsupport.Token, true, nil, 403)
	filtered = request("GET", "/admin/submissions?student=ONE&task=sample", testsupport.Token, true, nil, 200)
	if !bytes.Contains(filtered, []byte(own.ID)) || bytes.Contains(filtered, []byte(other.ID)) {
		t.Fatalf("unexpected rows filtered by student and task: %s", filtered)
	}
	for _, filter := range []string{"student=two&task=sample", "student=one&task=missing"} {
		filtered = request("GET", "/admin/submissions?"+filter, testsupport.Token, true, nil, 200)
		if !bytes.Equal(bytes.TrimSpace(filtered), []byte("[]")) {
			t.Fatalf("unexpected rows for %s: %s", filter, filtered)
		}
	}

	// Publish a new version while both existing submissions remain pinned to the original.
	var task postgres.AdminTask
	body = request("GET", "/admin/tasks/sample", testsupport.Token, true, nil, 200)
	if err := json.Unmarshal(body, &task); err != nil {
		t.Fatal(err)
	}
	task.Title = "Revised"
	request("PUT", "/admin/tasks", testsupport.Token, true, task, 204)
	request("PUT", "/admin/tasks", testsupport.Token, true, task, 409)
	published, err := postgres.GetTask(ctx, f.Pool, "sample")
	if err != nil || published.Version != 2 || published.Title != "Revised" {
		t.Fatalf("bad published task: %+v, %v", published, err)
	}
	if own.TaskVersionID != f.VersionID {
		t.Fatal("previous submission was not pinned")
	}

	request("PUT", "/admin/topics", testsupport.Token, true, map[string]any{"slug": "new-topic", "title": "New topic", "description": "", "create": true}, 204)
	task.Version, task.Slug, task.Topic = 0, "new-task", "new-topic"
	request("PUT", "/admin/tasks", testsupport.Token, true, task, 204)
	request("DELETE", "/admin/topics/new-topic", testsupport.Token, true, nil, 204)
	if _, err := postgres.GetTask(ctx, f.Pool, "new-task"); err != postgres.ErrTaskNotFound {
		t.Fatalf("archived task visible: %v", err)
	}
	if _, err := f.Pool.Exec(ctx, "update users set role = 'admin' where id = $1", f.UserID); err != nil {
		t.Fatal(err)
	}
	baseCertificate := map[string]any{"email": "two@example.test", "certificate": der}
	request("PUT", "/admin/certificates", testsupport.Token, true, baseCertificate, 400)

	cert.SerialNumber = big.NewInt(2)
	cert.ExtKeyUsage = []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
	reviewerDER, err := x509.CreateCertificate(rand.Reader, cert, cert, pub, key)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(reviewerDER)
	want := hex.EncodeToString(sum[:])
	reviewerPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: reviewerDER})
	upload := map[string]any{"email": "TWO@example.test", "certificate": reviewerPEM}
	var imported staffCertificate
	body = request("PUT", "/admin/certificates", testsupport.Token, true, upload, 200)
	if err := json.Unmarshal(body, &imported); err != nil || imported.Username != "two" || imported.Fingerprint != want {
		t.Fatalf("unexpected certificate record %+v: %v", imported, err)
	}
	upload["certificate"] = reviewerDER
	request("PUT", "/admin/certificates", testsupport.Token, true, upload, 200)
	upload["email"] = "one@example.test"
	request("PUT", "/admin/certificates", testsupport.Token, true, upload, 409)
	list := request("GET", "/admin/certificates", testsupport.Token, true, nil, 200)
	if !bytes.Contains(list, []byte(want)) {
		t.Fatal("attached certificate is missing from the active list")
	}
	request("PUT", "/admin/certificates", testsupport.Token, true, map[string]any{
		"email": "two@example.test", "fingerprint": want, "revoke": true,
	}, 204)
	list = request("GET", "/admin/certificates", testsupport.Token, true, nil, 200)
	if bytes.Contains(list, []byte(want)) {
		t.Fatal("revoked certificate appears active")
	}
	if _, err := f.Pool.Exec(ctx, "update staff_certificates set revoked_at = now()"); err != nil {
		t.Fatal(err)
	}
	request("GET", "/admin/me", testsupport.Token, true, nil, 403)
}
