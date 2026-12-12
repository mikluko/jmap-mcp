package server

import (
	"context"
	"fmt"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"sarak.sh/mikluko/jmap"

	// Register JMAP method response types for deserialization.
	_ "sarak.sh/mikluko/jmap/mail/email"
	_ "sarak.sh/mikluko/jmap/mail/emailsubmission"
	_ "sarak.sh/mikluko/jmap/mail/identity"
	_ "sarak.sh/mikluko/jmap/mail/mailbox"
	_ "sarak.sh/mikluko/jmap/sieve/sievescript"
)

// Option configures optional Server behavior.
type Option func(*Server)

// WithToken sets a static JMAP auth token (used in stdio mode).
func WithToken(token string) Option {
	return func(s *Server) { s.token = token }
}

// WithEmailSubmission enables the email_submission_set tool.
func WithEmailSubmission() Option {
	return func(s *Server) { s.enableEmailSubmission = true }
}

// WithSieve enables the sieve_get, sieve_set, and sieve_validate tools.
func WithSieve() Option {
	return func(s *Server) { s.enableSieve = true }
}

// WithAttachmentURL enables the email_attachment_url tool and the
// /attachments/ streaming endpoint (http mode only). secret seals URL claims;
// empty means a random per-process key. externalURL overrides the
// request-derived base URL when building download links. ttl is how long a
// link works: until then, anyone holding it can fetch the attachment.
func WithAttachmentURL(secret string, externalURL string, ttl time.Duration) Option {
	return func(s *Server) {
		urler, err := newAttachmentURLer(secret)
		if err != nil {
			// crypto/rand or AES setup failure is unrecoverable at startup
			panic(fmt.Sprintf("attachment URL setup: %v", err))
		}
		s.attachmentURL = urler
		s.externalURL = externalURL
		s.attachmentURLTTL = ttl
	}
}

// Server wraps the MCP server and JMAP client.
type Server struct {
	mcp                   *mcp.Server
	sessionURL            string
	token                 string // static token for stdio mode; empty in HTTP-only mode
	enableEmailSubmission bool
	enableSieve           bool
	attachmentURL         *attachmentURLer // nil unless signed attachment URLs are enabled
	externalURL           string           // explicit base URL for signed download links
	attachmentURLTTL      time.Duration    // lifetime of signed download links
}

// NewServer creates a new MCP server with JMAP tools.
func NewServer(version, sessionURL string, opts ...Option) *Server {
	mcpServer := mcp.NewServer(&mcp.Implementation{
		Name:    "jmap-mcp",
		Version: version,
	}, &mcp.ServerOptions{
		Instructions: serverInstructions,
	})

	s := &Server{
		mcp:        mcpServer,
		sessionURL: sessionURL,
	}
	for _, opt := range opts {
		opt(s)
	}

	s.registerTools()

	return s
}

// MCP returns the underlying MCP server instance.
func (s *Server) MCP() *mcp.Server {
	return s.mcp
}

// resolveToken returns the JMAP auth token, preferring context (HTTP mode)
// over the static token (stdio mode).
func (s *Server) resolveToken(ctx context.Context) (string, error) {
	if t := TokenFromContext(ctx); t != "" {
		return t, nil
	}
	if s.token != "" {
		return s.token, nil
	}
	return "", fmt.Errorf("no JMAP auth token available")
}

// jmapClient creates a JMAP client using the resolved token, authenticates
// the session, and returns the ready client.
func (s *Server) jmapClient(ctx context.Context) (*jmap.Client, error) {
	token, err := s.resolveToken(ctx)
	if err != nil {
		return nil, err
	}
	client := (&jmap.Client{SessionEndpoint: s.sessionURL}).WithAccessToken(token)
	if err := client.Authenticate(); err != nil {
		return nil, fmt.Errorf("jmap session: %w", err)
	}
	return client, nil
}
