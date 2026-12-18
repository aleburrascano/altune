package service_test

import (
	"altune/api/playback/internal/adapters/memory"
	"altune/api/shared/ids"
	"altune/api/shared/ids/idstest"
	"altune/api/shared/logging"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func trkId(name string) ids.TrackId {
	return ids.TrackIdFromUUID(idstest.Named(name))
}

func auditRecord(t *testing.T, logs *logging.Capture, msg string) map[string]any {
	t.Helper()
	var found map[string]any
	for _, line := range strings.Split(strings.TrimSpace(logs.String()), "\n") {
		var rec map[string]any
		if err := json.Unmarshal([]byte(line), &rec); err != nil || rec["msg"] != msg {
			continue
		}
		if found != nil {
			t.Fatalf("%q emitted more than once; logs=%s", msg, logs.String())
		}
		found = rec
	}
	if found == nil {
		t.Fatalf("no %q audit record; logs=%s", msg, logs.String())
	}
	return found
}

type undeletableQueueRepo struct {
	*memory.QueueStateRepo
	Err error
}

func (r *undeletableQueueRepo) EraseForUser(_ context.Context, _ ids.UserId) error {
	return r.Err
}

func (r *undeletableQueueRepo) EraseForUsers(_ context.Context, _ []ids.UserId) error {
	return r.Err
}
