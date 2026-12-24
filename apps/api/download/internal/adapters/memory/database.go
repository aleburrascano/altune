package memory

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
	"fmt"
	"slices"
	"sync"
	"time"
)

type Database struct {
	mu         sync.Mutex
	tracks     []ids.TrackId
	queues     []*Queue
	outbox     *EventOutbox
	rejections *RejectionRepo
	upgrades   *UpgradeState
	cooldowns  *CooldownStore
	statuses   *Ledger
	evidence   *AcquisitionEvidence
}

var _ ports.Database = (*Database)(nil)

func NewDatabase(now clock.Func) *Database {
	return &Database{
		outbox:     NewEventOutbox(),
		rejections: NewRejectionRepo(now),
		upgrades:   NewUpgradeState(now),
		cooldowns:  MustNewCooldownStore(now),
		evidence:   NewAcquisitionEvidence(),
	}
}

func (db *Database) UnqueuedTracks() ports.UnqueuedTrackFinder { return holdsNoTracks{} }

func (db *Database) RunningJobs() ports.RunningJobFinder { return NewRunningJobs(db.openQueues) }

func (db *Database) Attempts() ports.AttemptFinder { return NewRunningJobs(db.openQueues) }

func (db *Database) openQueues() []*Queue {
	db.mu.Lock()
	defer db.mu.Unlock()
	return slices.Clone(db.queues)
}

func (db *Database) Rejections() ports.RejectionStore { return db.rejections }

func (db *Database) Outcomes() ports.OutcomeRecorder { return forgetsOutcomes{} }

func (db *Database) Upgrades() ports.UpgradeRecords { return db.upgrades }

func (db *Database) Cooldowns() ports.CooldownStore { return db.cooldowns }

func (db *Database) JobQueue(ports.RequeueRules) ports.QueueFactory {
	return func(wake chan<- struct{}, now clock.Func) ports.DownloadQueue {
		db.mu.Lock()
		defer db.mu.Unlock()
		queue := NewQueue(wake, now, db.tracks...)
		if db.statuses != nil {
			queue.ReadStatusesFrom(db.statuses)
		}
		db.queues = append(db.queues, queue)
		return queue
	}
}

func (db *Database) ReadStatusesFrom(ledger *Ledger) {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.statuses = ledger
	for _, queue := range db.queues {
		queue.ReadStatusesFrom(ledger)
	}
}

func (db *Database) AddTrack(trackID ids.TrackId) {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.tracks = append(db.tracks, trackID)
	db.rejections.AddTrack(trackID)
	db.upgrades.AddTrack(trackID)
	db.cooldowns.AddTrack(trackID)
	for _, queue := range db.queues {
		queue.AddTrack(trackID)
	}
}

func (db *Database) JobNotifier(clock.Sleeper) ports.JobNotifier { return neverWakes{} }

func (db *Database) EventOutbox() ports.EventOutbox { return db.outbox }

func (db *Database) AcquisitionEvidence() ports.AcquisitionEvidence { return db.evidence }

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
