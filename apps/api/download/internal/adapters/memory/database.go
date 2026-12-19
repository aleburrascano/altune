package memory

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
	"fmt"
	"time"
)

type Database struct {
	outbox     *EventOutbox
	rejections *RejectionRepo
	upgrades   *UpgradeState
	cooldowns  *CooldownStore
}

var _ ports.Database = (*Database)(nil)

func NewDatabase(now clock.Func) *Database {
	return &Database{
		outbox:     NewEventOutbox(),
		rejections: NewRejectionRepo(now),
		upgrades:   NewUpgradeState(now),
		cooldowns:  MustNewCooldownStore(now),
	}
}

func (db *Database) UnqueuedTracks() ports.UnqueuedTrackFinder { return holdsNoTracks{} }

func (db *Database) Rejections() ports.RejectionStore { return db.rejections }

func (db *Database) Outcomes() ports.OutcomeRecorder { return forgetsOutcomes{} }

func (db *Database) Upgrades() ports.UpgradeRecords { return db.upgrades }

func (db *Database) Cooldowns() ports.CooldownStore { return db.cooldowns }

func (db *Database) JobQueue(ports.RequeueRules) ports.QueueFactory { return NewQueueFactory() }

func (db *Database) AddTrack(trackID ids.TrackId) {
	db.upgrades.AddTrack(trackID)
	db.cooldowns.AddTrack(trackID)
}

func (db *Database) JobNotifier(clock.Sleeper) ports.JobNotifier { return neverWakes{} }

func (db *Database) EventOutbox() ports.EventOutbox { return db.outbox }

func (db *Database) Retention() (outcomes, rejections ports.RetentionPruner) {
	return keepsEverything{}, keepsEverything{}
}

func trackSet(tracks []ids.TrackId) map[ids.TrackId]bool {
	known := make(map[ids.TrackId]bool, len(tracks))
	for _, id := range tracks {
		known[id] = true
	}
	return known
}

func refusedRow(rule string) error { return fmt.Errorf("%w: %s", core.ErrRowRefused, rule) }

type holdsNoTracks struct{}

func (holdsNoTracks) FindUnqueued(context.Context, time.Time, int) ([]core.UnqueuedTrack, error) {
	return nil, nil
}

type forgetsOutcomes struct{}

func (forgetsOutcomes) Record(context.Context, core.AcquisitionOutcome) error { return nil }

type neverWakes struct{}

func (neverWakes) Listen(context.Context, chan<- struct{}) {}

type keepsEverything struct{}

func (keepsEverything) Prune(context.Context, time.Time) (int64, error) { return 0, nil }
