package utils

import (
	"regexp"
	"testing"
)

var uuidV7Pattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestNewUUID(t *testing.T) {
	first := NewUUID()
	second := NewUUID()

	if !uuidV7Pattern.MatchString(first) {
		t.Fatalf("NewUUID() = %q, does not match UUIDv7 format", first)
	}
	if !uuidV7Pattern.MatchString(second) {
		t.Fatalf("NewUUID() = %q, does not match UUIDv7 format", second)
	}
	if first == second {
		t.Fatalf("NewUUID() generated duplicate values: %q", first)
	}
}
