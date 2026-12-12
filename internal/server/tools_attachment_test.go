package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"sarak.sh/mikluko/jmap/mail/email"
)

func TestSelectAttachment(t *testing.T) {
	one := &email.BodyPart{BlobID: "b1", Name: "a.pdf", Type: "application/pdf", Size: 10}
	two := &email.BodyPart{BlobID: "b2", Name: "b.png", Type: "image/png", Size: 20}

	t.Run("no attachments", func(t *testing.T) {
		if _, err := selectAttachment(nil, ""); err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("sole attachment without blob_id", func(t *testing.T) {
		part, err := selectAttachment([]*email.BodyPart{one}, "")
		if err != nil {
			t.Fatal(err)
		}
		if part != one {
			t.Fatalf("got %v, want %v", part, one)
		}
	})

	t.Run("multiple attachments require blob_id", func(t *testing.T) {
		_, err := selectAttachment([]*email.BodyPart{one, two}, "")
		if err == nil {
			t.Fatal("expected error")
		}
		if !strings.Contains(err.Error(), "b.png") {
			t.Fatalf("error should list attachments, got: %v", err)
		}
	})

	t.Run("match by blob_id", func(t *testing.T) {
		part, err := selectAttachment([]*email.BodyPart{one, two}, "b2")
		if err != nil {
			t.Fatal(err)
		}
		if part != two {
			t.Fatalf("got %v, want %v", part, two)
		}
	})

	t.Run("unknown blob_id", func(t *testing.T) {
		_, err := selectAttachment([]*email.BodyPart{one, two}, "nope")
		if err == nil {
			t.Fatal("expected error")
		}
		if !strings.Contains(err.Error(), "a.pdf") {
			t.Fatalf("error should list attachments, got: %v", err)
		}
	})
}

func TestFormatAttachmentList(t *testing.T) {
	parts := []*email.BodyPart{
		{BlobID: "b1", Name: "report.pdf", Type: "application/pdf", Size: 1234},
		{BlobID: "b2", Type: "image/png", Size: 20},
	}
	got := formatAttachmentList(parts, "  ")
	want := "  report.pdf (application/pdf, 1234 bytes) [blob: b1]\n  (unnamed) (image/png, 20 bytes) [blob: b2]"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}

// newFakeJMAP serves a session and an Email/get answer with one email, e1,
// that has a single attachment.
func newFakeJMAP(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	mux.HandleFunc("GET /session", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `{
			"capabilities": {"urn:ietf:params:jmap:core": {}, "urn:ietf:params:jmap:mail": {}},
			"primaryAccounts": {"urn:ietf:params:jmap:mail": "a1"},
			"apiUrl": "%s/api"
		}`, srv.URL)
	})
	mux.HandleFunc("POST /api", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			MethodCalls [][]any `json:"methodCalls"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		fmt.Fprintf(w, `{"methodResponses": [["Email/get", {"accountId": "a1", "list": [
			{"id": "e1", "attachments": [{"blobId": "b1", "name": "report.pdf", "type": "application/pdf", "size": 3}]}
		]}, %q]]}`, req.MethodCalls[0][2])
	})
	return srv
}

func TestEmailAttachmentURLExpiry(t *testing.T) {
	const ttl = 90 * time.Second
	srv := NewServer("test", newFakeJMAP(t).URL+"/session",
		WithToken("secret-token"),
		WithAttachmentURL("test-secret", "https://mcp.example.com", ttl))

	before := time.Now()
	res, _, err := srv.handleEmailAttachmentURL(t.Context(), nil, EmailAttachmentURLInput{EmailID: "e1"})
	if err != nil {
		t.Fatal(err)
	}
	after := time.Now()
	text := res.Content[0].(*mcp.TextContent).Text
	if res.IsError {
		t.Fatalf("tool error: %s", text)
	}
	if !strings.Contains(text, "for the next 90 seconds") {
		t.Errorf("result does not give the lifetime: %s", text)
	}

	_, rest, _ := strings.Cut(text, "https://mcp.example.com/attachments/")
	opaque, _, _ := strings.Cut(rest, "\n")
	claims, err := srv.attachmentURL.open(opaque)
	if err != nil {
		t.Fatalf("open %q: %v", opaque, err)
	}
	if lo, hi := before.Add(ttl).Unix(), after.Add(ttl).Unix(); claims.Exp < lo || claims.Exp > hi {
		t.Errorf("expiry %d, want between %d and %d", claims.Exp, lo, hi)
	}
}
