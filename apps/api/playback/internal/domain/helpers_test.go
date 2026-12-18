package domain_test

import (
	"altune/api/playback/internal/domain"
	"altune/api/shared/ids"
	"errors"
	"strings"
	"testing"
)

func joinIDs(trackIds []domain.TrackID) string {
	parts := make([]string, len(trackIds))
	for i, id := range trackIds {
		parts[i] = string(id)
	}
	return strings.Join(parts, ",")
}

const (
	maxQueueLength      = 10000
	maxQueueStringBytes = 4096
)

const (
	canonicalTrackA = "3f2504e0-4f89-11d3-9a0c-0305e82c3301"
	canonicalTrackB = "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
)

func testUser() ids.UserId {
	return ids.NewUserId(ids.Real())
}

func validationCode(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		t.Fatal("expected a validation error, got nil")
	}
	var invalid *domain.ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("error = %T (%v), want a domain validation error", err, err)
	}
	return "playback." + string(invalid.Kind)
}
