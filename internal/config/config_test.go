package config

import (
	"flag"
	"os"
	"testing"
	"time"
)

func TestLoadConfigAttachmentURLTTL(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    time.Duration
		wantErr bool
	}{
		{name: "default", want: 5 * time.Minute},
		{name: "set", args: []string{"-attachment-url-ttl=90s"}, want: 90 * time.Second},
		{name: "shortest", args: []string{"-attachment-url-ttl=1s"}, want: time.Second},
		{name: "below a second", args: []string{"-attachment-url-ttl=999ms"}, wantErr: true},
		{name: "zero", args: []string{"-attachment-url-ttl=0"}, wantErr: true},
		{name: "negative", args: []string{"-attachment-url-ttl=-5m"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setCommandLine(t, append([]string{"-mode=http"}, tt.args...)...)
			t.Setenv("JMAP_SESSION_URL", "https://jmap.example.invalid/session")

			cfg, err := LoadConfig()
			if tt.wantErr {
				if err == nil {
					t.Fatalf("got TTL %s, want an error", cfg.AttachmentURLTTL)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.AttachmentURLTTL != tt.want {
				t.Errorf("got TTL %s, want %s", cfg.AttachmentURLTTL, tt.want)
			}
		})
	}
}

// setCommandLine gives the test a flag set and arguments of its own, since
// LoadConfig registers its flags on the process-wide flag.CommandLine.
func setCommandLine(t *testing.T, args ...string) {
	t.Helper()
	oldFlags, oldArgs := flag.CommandLine, os.Args
	t.Cleanup(func() { flag.CommandLine, os.Args = oldFlags, oldArgs })
	flag.CommandLine = flag.NewFlagSet("jmap-mcp", flag.ContinueOnError)
	os.Args = append([]string{"jmap-mcp"}, args...)
}
