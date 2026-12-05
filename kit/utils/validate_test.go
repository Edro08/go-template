package utils

import (
	"errors"
	"strings"
	"testing"

	"go-template/kit/errs"
)

type customString string

type sampleDep struct{}

func TestValidateRequired(t *testing.T) {
	var typedNilPtr *sampleDep
	var nilSlice []string
	var nilMap map[string]string
	var nilFunc func()

	tests := []struct {
		name        string
		checks      []RequiredCheck
		wantErr     bool
		wantMissing string
	}{
		{
			name: "all valid values pass",
			checks: []RequiredCheck{
				{Name: "url", Value: "https://api.example.com"},
				{Name: "alias", Value: customString("ok")},
				{Name: "dep", Value: &sampleDep{}},
				{Name: "slice", Value: []string{"a"}},
				{Name: "count", Value: 0},
				{Name: "flag", Value: false},
			},
		},
		{
			name:        "untyped nil fails",
			checks:      []RequiredCheck{{Name: "logger", Value: nil}},
			wantErr:     true,
			wantMissing: "logger",
		},
		{
			name:        "typed nil pointer in interface fails",
			checks:      []RequiredCheck{{Name: "repo", Value: typedNilPtr}},
			wantErr:     true,
			wantMissing: "repo",
		},
		{
			name:        "blank string fails",
			checks:      []RequiredCheck{{Name: "endpoint", Value: "   "}},
			wantErr:     true,
			wantMissing: "endpoint",
		},
		{
			name:        "blank string alias fails",
			checks:      []RequiredCheck{{Name: "tenant", Value: customString(" \t ")}},
			wantErr:     true,
			wantMissing: "tenant",
		},
		{
			name:        "nil slice fails",
			checks:      []RequiredCheck{{Name: "items", Value: nilSlice}},
			wantErr:     true,
			wantMissing: "items",
		},
		{
			name:        "nil map fails",
			checks:      []RequiredCheck{{Name: "headers", Value: nilMap}},
			wantErr:     true,
			wantMissing: "headers",
		},
		{
			name:        "nil func fails",
			checks:      []RequiredCheck{{Name: "callback", Value: nilFunc}},
			wantErr:     true,
			wantMissing: "callback",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateRequired(tc.checks...)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ValidateRequired() = nil, want error wrapping ErrMissingValue")
				}
				if !errors.Is(err, errs.ErrMissingValue) {
					t.Fatalf("ValidateRequired() error = %v, want ErrMissingValue", err)
				}
				if !strings.Contains(err.Error(), tc.wantMissing) {
					t.Fatalf("ValidateRequired() error = %q, want field name %q", err.Error(), tc.wantMissing)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidateRequired() unexpected error = %v", err)
			}
		})
	}
}
