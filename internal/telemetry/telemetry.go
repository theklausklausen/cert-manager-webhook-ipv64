// Package telemetry wires up optional Sentry/GlitchTip error reporting.
package telemetry

import (
	"crypto/x509"
	"fmt"
	"os"
	"time"

	"github.com/getsentry/sentry-go"
)

// DSNFromEnv returns the Sentry DSN. SENTRY_DSN is the supported name; SENTRY_DNS is the old,
// misspelled name and is only kept as a fallback.
func DSNFromEnv(getenv func(string) string) string {
	if dsn := getenv("SENTRY_DSN"); dsn != "" {
		return dsn
	}
	return getenv("SENTRY_DNS")
}

// CertPool returns the system roots extended with the PEM bundle at path. Needed for a
// self-hosted Sentry/GlitchTip behind a private CA; without it events are dropped silently.
func CertPool(path string) (*x509.CertPool, error) {
	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		pool = x509.NewCertPool()
	}
	pem, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read sentry CA bundle: %w", err)
	}
	if !pool.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("no certificates found in sentry CA bundle %q", path)
	}
	return pool, nil
}

// Init enables Sentry when dsn is not empty. caCertsPath is optional.
func Init(dsn, caCertsPath, release string) error {
	if dsn == "" {
		return nil
	}
	options := sentry.ClientOptions{Dsn: dsn, Release: release}
	if caCertsPath != "" {
		pool, err := CertPool(caCertsPath)
		if err != nil {
			return err
		}
		options.CaCerts = pool
	}
	return sentry.Init(options)
}

// Capture reports err (if any) and waits briefly so the event leaves the process. It does
// nothing when Sentry is not initialized.
func Capture(err error) {
	if err == nil || sentry.CurrentHub().Client() == nil {
		return
	}
	sentry.CaptureException(err)
	sentry.Flush(2 * time.Second)
}
