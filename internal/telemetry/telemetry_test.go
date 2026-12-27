package telemetry

import (
	"os"
	"path/filepath"
	"testing"
)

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
