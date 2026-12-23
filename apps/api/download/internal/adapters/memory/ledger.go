package memory

import (
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
)

var ErrVersionConflict = errors.New("track version conflict")

const (
	maxRejectedSourceKeys = 25
)

type LedgerTrack struct {
	core.TrackSnapshot
	ClaimNumber   core.ClaimNumber
	FailureReason string
	Provenance    music.DownloadProvenance
	Confidence    float64
}

type Ledger struct {
	mu       sync.Mutex
	tracks   map[ids.TrackId]LedgerTrack
	writeErr error
	staged   []core.PipelineEvent
}

var _ ports.LibraryTracks = (*Ledger)(nil)

func NewLedger(tracks ...LedgerTrack) *Ledger {
	l := &Ledger{tracks: make(map[ids.TrackId]LedgerTrack)}
	for _, track := range tracks {
		l.Seed(track)
	}
	return l
}

func (l *Ledger) Next(from core.TrackStatus, event core.TrackEvent) (core.TrackStatus, error) {
	next, err := music.Transition(from, event)
	if err != nil {
		return from, fmt.Errorf("next status: %w", err)
	}
	return next, nil
}

func (l *Ledger) Claimable() []core.TrackStatus { return music.ClaimableStatuses() }

func (l *Ledger) Upgradable() []core.TrackStatus { return music.UpgradableStatuses() }

func (l *Ledger) Seed(track LedgerTrack) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.tracks[track.ID] = copyTrack(track)
}

func (l *Ledger) TrackIDs() []ids.TrackId {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Collect(maps.Keys(l.tracks))
}

func (l *Ledger) Track(id ids.TrackId) (LedgerTrack, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	track, ok := l.tracks[id]
	if !ok {
		return LedgerTrack{}, false
	}
	return copyTrack(track), true
}

func (l *Ledger) DeleteTrack(id ids.TrackId) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.tracks, id)
}

func (l *Ledger) FailWrites(err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.writeErr = err
}

func (l *Ledger) Get(_ context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	track, ok := l.tracks[id]
	if !ok || track.UserId != userId {
		return nil, core.ErrTrackNotFound
	}
	snapshot := copyTrack(track).TrackSnapshot
	return &snapshot, nil
}

func (l *Ledger) NamesOf(_ context.Context, userID ids.UserId, trackIDs []ids.TrackId) (map[ids.TrackId]core.TrackName, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	names := make(map[ids.TrackId]core.TrackName, len(trackIDs))
	for _, id := range trackIDs {
		if track, ok := l.tracks[id]; ok && track.UserId == userID {
			names[id] = core.TrackName{Title: track.Title, Artist: track.Artist}
		}
	}
	return names, nil
}

func (l *Ledger) AudioRefInUse(_ context.Context, audioRef core.AudioRef, excludeTrackID ids.TrackId) (bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for id, track := range l.tracks {
		if id != excludeTrackID && track.AudioRef != nil && *track.AudioRef == audioRef {
			return true, nil
		}
	}
	return false, nil
}

func (l *Ledger) Complete(_ context.Context, claim core.TrackClaim, c core.Completion) error {
	err := l.update(claim, func(track *LedgerTrack) error {
		if err := settleAudio(track, c); err != nil {
			return err
		}
		recordCompletion(track, c)
		if err := relabel(track, c.Relabel); err != nil {
			return err
		}
		adoptISRC(track, c.ISRC)
		return nil
	})
	if err == nil {
		l.stage(c.Events)
	}
	return err
}

func (l *Ledger) stage(events []core.PipelineEvent) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, event := range events {
		if !slices.ContainsFunc(l.staged, func(have core.PipelineEvent) bool { return have.EventID() == event.EventID() }) {
			l.staged = append(l.staged, event)
		}
	}
}

func (l *Ledger) StagedEvents() []core.PipelineEvent {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.staged)
}

func (l *Ledger) Fail(_ context.Context, claim core.TrackClaim, reason string) error {
	return l.update(claim, func(track *LedgerTrack) error {
		next, err := music.Transition(track.Status, core.EventFailPending)
		if err != nil {
			return illegalTransition("fail acquisition", track.Status)
		}
		if reason == "" {
			return errors.New("failure reason required for failed status")
		}
		track.Status, track.FailureReason, track.AudioRef, track.Streamable = next, reason, nil, false
		return nil
	})
}

func (l *Ledger) Refuse(ctx context.Context, claim core.TrackClaim) error {
	return l.Fail(ctx, claim, string(music.FailureAcquisitionRefused))
}

func (l *Ledger) RevertAt(_ context.Context, snapshot core.TrackSnapshot) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	track, ok := l.tracks[snapshot.ID]
	if !ok || track.UserId != snapshot.UserId {
		return core.ErrTrackNotFound
	}
	if track.Version != snapshot.Version {
		return fmt.Errorf("revert to pending at version %d, track is at %d: %w", snapshot.Version, track.Version, ErrVersionConflict)
	}
	next, err := music.Transition(track.Status, core.EventRevertToPending)
	if err != nil {
		return illegalTransition("revert to pending", track.Status)
	}
	track.Status, track.AudioRef, track.FailureReason, track.Streamable = next, nil, "", false
	return l.write(track)
}

func (l *Ledger) RequeueStep(trackIDs []ids.TrackId) database.Step {
	return database.StepOf(func(ctx context.Context, _ pgx.Tx) error { return l.RequeueAll(ctx, trackIDs) })
}

func (l *Ledger) Requeue(ctx context.Context, id ids.TrackId) error {
	return l.RequeueAll(ctx, []ids.TrackId{id})
}

func (l *Ledger) RequeueAll(_ context.Context, trackIDs []ids.TrackId) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	var requeued []LedgerTrack
	for _, id := range trackIDs {
		track, changed, err := l.requeued(id)
		if err != nil {
			return err
		}
		if changed {
			requeued = append(requeued, track)
		}
	}
	if len(requeued) > 0 && l.writeErr != nil {
		return fmt.Errorf("update track: %w", l.writeErr)
	}
	for _, track := range requeued {
		if err := l.write(track); err != nil {
			return err
		}
	}
	return nil
}

func (l *Ledger) requeued(id ids.TrackId) (track LedgerTrack, changed bool, err error) {
	track, ok := l.tracks[id]
	retryable := ok && slices.Contains(music.RetryableStatuses(), track.Status)
	if !ok || (!retryable && track.FailureReason == "") {
		return track, false, nil
	}
	track.FailureReason = ""
	if !retryable {
		return track, true, nil
	}
	next, err := music.Transition(track.Status, core.EventRevertToPending)
	if err != nil {
		return track, false, illegalTransition("revert to pending", track.Status)
	}
	track.Status = next
	return track, true, nil
}

func (l *Ledger) update(claim core.TrackClaim, mutate func(*LedgerTrack) error) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	stored, ok := l.tracks[claim.TrackID]
	if !ok || stored.UserId != claim.UserID {
		return core.ErrTrackNotFound
	}
	if err := claim.Number.CheckAgainst(stored.ClaimNumber); err != nil {
		return fmt.Errorf("write track %s: %w", claim.TrackID, err)
	}
	track := copyTrack(stored)
	if err := mutate(&track); err != nil {
		return err
	}
	return l.write(track)
}

func (l *Ledger) write(track LedgerTrack) error {
	if err := l.writeErr; err != nil {
		return fmt.Errorf("update track: %w", err)
	}
	track.Version++
	l.tracks[track.ID] = track
	return nil
}

func settleAudio(track *LedgerTrack, c core.Completion) error {
	if c.AudioRef == "" {
		return errors.New("audio_ref required for ready status")
	}
	event, op := core.EventMarkReady, "mark ready"
	if c.ReplaceAudio {
		event, op = core.EventReplaceAudio, "replace audio"
	}
	next, err := music.Transition(track.Status, event)
	if err != nil || (c.ReplaceAudio && !track.Streamable) || (!c.ReplaceAudio && track.Streamable && *track.AudioRef != c.AudioRef) {
		return illegalTransition(op, track.Status)
	}
	ref := c.AudioRef
	track.Status, track.AudioRef, track.FailureReason, track.Streamable = next, &ref, "", true
	return nil
}

func recordCompletion(track *LedgerTrack, c core.Completion) {
	if c.Duration.Known() {
		track.StoredDuration = c.Duration
	}
	if c.Provenance.Valid() {
		track.Provenance = c.Provenance
	}
	track.RejectedSourceKeys = withRejected(track.RejectedSourceKeys, c.RejectedSourceKeys)
	if c.SourceURL != "" {
		url := c.SourceURL
		track.AudioSourceURL = &url
	}
	if acceptsEvidence(c) {
		track.Confidence, track.Evidence = c.Confidence, core.StoredEvidence{Acquisition: c.Evidence.Clone()}
	}
}

func withRejected(stored, rejected []core.SourceKey) []core.SourceKey {
	for _, key := range rejected {
		if key != "" && !slices.Contains(stored, key) {
			stored = append(stored, key)
			stored = stored[max(0, len(stored)-maxRejectedSourceKeys):]
		}
	}
	return stored
}

func acceptsEvidence(c core.Completion) bool {
	inRange := c.Confidence >= 0 && c.Confidence <= 1
	if c.Evidence == nil || !inRange {
		return false
	}
	_, err := evidence.Write(*c.Evidence)
	return err == nil
}

func adoptISRC(track *LedgerTrack, isrc core.ISRC) {
	if isrc != "" && (track.ISRC == nil || *track.ISRC == "") {
		track.ISRC = &isrc
	}
}

func relabel(track *LedgerTrack, given *core.TrackLabel) error {
	if given == nil {
		return nil
	}
	label := *given
	title := strings.TrimSpace(label.Title)
	if title == "" || label.MBID == "" {
		return fmt.Errorf("relabel as recording %q titled %q: an MBID and a title are required", label.MBID, label.Title)
	}
	album := strings.TrimSpace(label.Album)
	if album == "" {
		album = title
	}
	mbid := label.MBID
	track.Title, track.Album, track.CatalogMBID = title, album, &mbid
	track.Year, track.ISRC, track.CatalogDuration = labelOptionals(label)
	return nil
}

func labelOptionals(label core.TrackLabel) (year *int, isrc *core.ISRC, duration music.TrackLength) {
	if label.Year != 0 {
		year = &label.Year
	}
	if label.ISRC != "" {
		isrc = &label.ISRC
	}
	return year, isrc, label.Duration
}

type illegalTransitionError struct {
	op     string
	status core.TrackStatus
}

func illegalTransition(op string, status core.TrackStatus) error {
	return illegalTransitionError{op: op, status: status}
}

func (e illegalTransitionError) Error() string {
	return fmt.Sprintf("%s from status %d: %v", e.op, e.status, core.ErrIllegalTransition)
}

func (e illegalTransitionError) Unwrap() error { return core.ErrIllegalTransition }

func copyTrack(track LedgerTrack) LedgerTrack {
	track.CatalogSources = slices.Clone(track.CatalogSources)
	track.RejectedSourceKeys = slices.Clone(track.RejectedSourceKeys)
	track.Evidence.Acquisition = track.Evidence.Acquisition.Clone()
	track.CatalogMBID = clonePointer(track.CatalogMBID)
	track.CatalogExplicit = clonePointer(track.CatalogExplicit)
	track.ISRC = clonePointer(track.ISRC)
	track.Year = clonePointer(track.Year)
	track.TrackNumber = clonePointer(track.TrackNumber)
	track.AlbumArtist = clonePointer(track.AlbumArtist)
	track.Genre = clonePointer(track.Genre)
	track.AudioRef = clonePointer(track.AudioRef)
	track.AudioSourceURL = clonePointer(track.AudioSourceURL)
	return track
}

func clonePointer[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}
