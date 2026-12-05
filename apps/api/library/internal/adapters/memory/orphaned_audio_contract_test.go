package memory_test

import (
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/contracttest"
	"altune/api/library/internal/domain"
	"altune/api/library/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/timingtest"
	"testing"
	"time"
)

func TestOrphanedAudioFake_Contract(t *testing.T) {
	contracttest.OrphanedAudioQueueContract(t, func(*testing.T) (ports.OrphanedAudioQueue, func(*domain.Track)) {
		tracks := memory.NewTrackRepo()
		return memory.NewOrphanedAudioQueue(tracks, clock.Now), tracks.Seed
	})
}

func TestOrphanedAudioFake_RefusesANilClock(t *testing.T) {
	timingtest.ExpectPanic(t, "NewOrphanedAudioQueue with a nil clock did not panic, want a refusal at construction", func() {
		memory.NewOrphanedAudioQueue(memory.NewTrackRepo(), nil)
	})
}

func TestOrphanedAudioFake_StampsRecordsWithTheInjectedClock(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	manual := clocktest.NewManual(start)
	q := memory.NewOrphanedAudioQueue(memory.NewTrackRepo(), manual.Func())

	if err := q.RecordOrphanedAudio(t.Context(), ports.OrphanedAudio{AudioRef: "audio/a.opus"}); err != nil {
		t.Fatal(err)
	}
	if got := q.Orphans["audio/a.opus"].RecordedAt; !got.Equal(start) {
		t.Errorf("RecordedAt = %v, want the injected clock's %v", got, start)
	}
}
