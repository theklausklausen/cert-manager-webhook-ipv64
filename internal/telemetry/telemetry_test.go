package telemetry

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDSNFromEnvPrefersCorrectName(t *testing.T) {
	env := map[string]string{"SENTRY_DSN": "new", "SENTRY_DNS": "old"}
	get := func(k string) string { return env[k] }
	if got := DSNFromEnv(get); got != "new" {
		t.Fatalf("got %q, want new", got)
	}
	delete(env, "SENTRY_DSN")
	if got := DSNFromEnv(get); got != "old" {
		t.Fatalf("fallback: got %q, want old", got)
	}
}

func TestInitWithoutDSNIsNoop(t *testing.T) {
	if err := Init("", "/does/not/matter", ""); err != nil {
		t.Fatal(err)
	}
	Capture(os.ErrInvalid) // must not panic when Sentry is disabled
}

func TestCertPoolRejectsMissingAndInvalidFiles(t *testing.T) {
	if _, err := CertPool("/does/not/exist.pem"); err == nil {
		t.Fatal("expected error for missing file")
	}
	bad := filepath.Join(t.TempDir(), "bad.pem")
	if err := os.WriteFile(bad, []byte("not a certificate"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := CertPool(bad); err == nil {
		t.Fatal("expected error for invalid PEM")
	}
}
