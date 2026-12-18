package ipv64

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDNSRecordResponses(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		status     int
		body       string
		wantErrors []string
	}{
		{
			name: "add failure", method: http.MethodPost, status: http.StatusForbidden,
			body:       `{"info":"permission denied","status":"error","add_record":"not allowed"}`,
			wantErrors: []string{"403 Forbidden", `info="permission denied"`, `status="error"`, `add_record="not allowed"`},
		},
		{
			name: "delete failure", method: http.MethodDelete, status: http.StatusTooManyRequests,
			body:       `{"info":"rate limit exceeded","status":"error","del_record":"try later"}`,
			wantErrors: []string{"429 Too Many Requests", `info="rate limit exceeded"`, `status="error"`, `del_record="try later"`},
		},
		{
			name: "already present", method: http.MethodPost, status: http.StatusBadRequest,
			body: `{"add_record":"dns record already there"}`,
		},
		{
			name: "add success", method: http.MethodPost, status: http.StatusCreated,
			body: `{"status":"success"}`,
		},
		{
			name: "delete success", method: http.MethodDelete, status: http.StatusAccepted,
			body: `{"status":"success"}`,
		},
		{
			name: "delete not found", method: http.MethodDelete, status: http.StatusNotFound,
			body: `{"status":"error","info":"not found","del_record":"record not found"}`,
		},
		{
			name: "invalid add response", method: http.MethodPost, status: http.StatusBadGateway,
			body:       `<html>bad gateway</html>`,
			wantErrors: []string{"decoding add record response", "502 Bad Gateway", `content-type="application/json"`},
		},
		{
			name: "invalid delete response", method: http.MethodDelete, status: http.StatusBadGateway,
			body:       `<html>bad gateway</html>`,
			wantErrors: []string{"decoding delete record response", "502 Bad Gateway", `content-type="application/json"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tt.method {
					t.Errorf("method = %q, want %q", r.Method, tt.method)
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				fmt.Fprint(w, tt.body)
			}))
			defer server.Close()

			client := &Client{apiURL: server.URL, token: "secret-api-token"}
			var err error
			if tt.method == http.MethodPost {
				err = client.AddDNSRecord("example.com", "_acme-challenge.example.com.", "txt-value", "TXT")
			} else {
				err = client.DeleteDNSRecord("example.com", "_acme-challenge.example.com.", "txt-value", "TXT")
			}
			if len(tt.wantErrors) == 0 {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("expected an error")
			}
			for _, want := range tt.wantErrors {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not contain %q", err, want)
				}
			}
			for _, secret := range []string{"secret-api-token", "txt-value"} {
				if strings.Contains(err.Error(), secret) {
					t.Errorf("error exposes %q", secret)
				}
			}
		})
	}
}

func TestNewClientUsesLatestToken(t *testing.T) {
	NewClient("old-token")
	if got := NewClient("new-token").token; got != "new-token" {
		t.Fatalf("token = %q, want new-token", got)
	}
}
