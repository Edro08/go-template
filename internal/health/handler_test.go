package health

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-template/internal/health/checks"

	"github.com/edro08/go-utils/logger"
)

type stubCheck struct {
	result checks.Result
}

func (s stubCheck) Name() string                          { return s.result.Name }
func (s stubCheck) Type() string                          { return s.result.Type }
func (s stubCheck) Technology() string                    { return s.result.Technology }
func (s stubCheck) Check(_ context.Context) checks.Result { return s.result }

func Test_Handler_Live(t *testing.T) {
	h := NewHandler(nil)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health/live", nil)
	rec := httptest.NewRecorder()

	h.Live(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("Live() status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func Test_Handler_Startup(t *testing.T) {
	tests := []struct {
		name      string
		markReady bool
		wantCode  int
	}{
		{
			name:      "returns service unavailable before startup completes",
			markReady: false,
			wantCode:  http.StatusServiceUnavailable,
		},
		{
			name:      "returns ok after MarkStartupReady",
			markReady: true,
			wantCode:  http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(nil)
			if tt.markReady {
				h.MarkStartupReady()
			}

			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health/startup", nil)
			rec := httptest.NewRecorder()
			h.Startup(rec, req)

			if rec.Code != tt.wantCode {
				t.Fatalf("Startup() status = %d, want %d", rec.Code, tt.wantCode)
			}
		})
	}
}

func Test_Handler_Ready(t *testing.T) {
	errDown := errors.New("connection refused")

	tests := []struct {
		name       string
		withLogger bool
		deps       []checks.Check
		wantCode   int
		wantStatus string
		wantLog    string
	}{
		{
			name:       "returns ok when no dependencies are registered",
			deps:       nil,
			wantCode:   http.StatusOK,
			wantStatus: checks.StatusOK,
		},
		{
			name: "returns ok when all dependencies pass",
			deps: []checks.Check{
				stubCheck{result: checks.Result{
					Name:       "primary-db",
					Status:     checks.StatusOK,
					Type:       "database",
					Technology: "postgresql",
				}},
			},
			wantCode:   http.StatusOK,
			wantStatus: checks.StatusOK,
		},
		{
			name:       "returns service unavailable when a dependency is nil",
			deps:       []checks.Check{nil},
			wantCode:   http.StatusServiceUnavailable,
			wantStatus: "unavailable",
		},
		{
			name:       "logs error and returns service unavailable when dependency fails",
			withLogger: true,
			deps: []checks.Check{
				stubCheck{result: checks.Result{
					Name:       "primary-db",
					Status:     checks.StatusFail,
					Type:       "database",
					Technology: "postgresql",
					Error:      errDown,
				}},
			},
			wantCode:   http.StatusServiceUnavailable,
			wantStatus: "unavailable",
			wantLog:    "readiness check failed",
		},
		{
			name:       "returns service unavailable without logger when dependency fails",
			withLogger: false,
			deps: []checks.Check{
				stubCheck{result: checks.Result{
					Name:   "cache",
					Status: checks.StatusFail,
					Error:  errDown,
				}},
			},
			wantCode:   http.StatusServiceUnavailable,
			wantStatus: "unavailable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			var log logger.ILogger
			if tt.withLogger {
				l, err := logger.New(logger.Options{
					Format: logger.FormatJSON,
					Writer: &buf,
				})
				if err != nil {
					t.Fatalf("logger.New() error = %v", err)
				}
				t.Cleanup(func() { _ = l.Close() })
				log = l
			}

			h := NewHandler(log, tt.deps...)
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health/ready", nil)
			rec := httptest.NewRecorder()

			h.Ready(rec, req)

			if rec.Code != tt.wantCode {
				t.Fatalf("Ready() status = %d, want %d", rec.Code, tt.wantCode)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Fatalf("Ready() Content-Type = %q, want application/json", ct)
			}

			var body response
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("decode response error = %v", err)
			}
			if body.Status != tt.wantStatus {
				t.Fatalf("Ready() body.Status = %q, want %q", body.Status, tt.wantStatus)
			}
			if tt.wantLog != "" && !strings.Contains(buf.String(), tt.wantLog) {
				t.Fatalf("expected log %q in %q", tt.wantLog, buf.String())
			}
		})
	}
}
