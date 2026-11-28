package download

import (
	"context"
	"errors"
	"testing"
)

func TestValidateSourceURLRejectsUnsafeInputs(t *testing.T) {
	cases := []string{
		"--version",
		"-o/tmp/x",
		"file:///etc/passwd",
		"ftp://example.com/file",
		"http://localhost/",
		"http://127.0.0.1/",
		"http://[::1]/",
		"http://169.254.169.254/latest/meta-data/",
		"http://10.0.0.1/",
		"http://user:password@example.com/",
		"javascript:alert(1)",
		"",
	}
	for _, raw := range cases {
		if _, err := validateSourceURL(context.Background(), raw); !errors.Is(err, ErrInvalidSource) {
			t.Errorf("validateSourceURL(%q) = %v, want ErrInvalidSource", raw, err)
		}
	}
}

func TestValidateSourceURLAcceptsPublicHTTP(t *testing.T) {
	if _, err := validateSourceURL(context.Background(), "http://8.8.8.8/audio"); err != nil {
		t.Fatalf("expected public IP to be accepted: %v", err)
	}
}
