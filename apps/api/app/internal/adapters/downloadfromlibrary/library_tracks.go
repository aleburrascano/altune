package downloadfromlibrary

import (
	"altune/api/download"
	"altune/api/library"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/redact"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

const maxAttempts = 5

type TrackStore interface {
	GetByID(ctx context.Context, id library.TrackId, userId ids.UserId) (*library.Track, error)
	Update(ctx context.Context, track *library.Track, expectedVersion int) error
	UpdateFenced(ctx context.Context, track *library.Track, expectedVersion, fence int, alongside database.TxWork) error
	AudioRefInUse(ctx context.Context, audioRef string, excludeTrackID library.TrackId) (bool, error)
	Requeue(ctx context.Context, id library.TrackId) error
	RequeueStep(trackIDs []library.TrackId) database.TxWork
}

type EventStager interface {
	Stage(events []download.PipelineEvent) database.Step
}

type LibraryTracks struct {
	Rules
	store  TrackStore
	now    clock.Func
	source ids.Source
	outbox EventStager
}

var _ download.TrackLibrary = (*LibraryTracks)(nil)

func NewLibraryTracks(store TrackStore, now clock.Func, source ids.Source, outbox EventStager) *LibraryTracks {
	if now == nil {
		panic("downloadfromlibrary: NewLibraryTracks requires a clock")
	}
	if source == nil {
		panic("downloadfromlibrary: NewLibraryTracks requires an id source")
	}
	if outbox == nil {
		panic("downloadfromlibrary: NewLibraryTracks requires an event outbox, or a completion's pipeline events are lost with a crash")
	}
	return &LibraryTracks{store: store, now: now, source: source, outbox: outbox}
}

func (l *LibraryTracks) AudioRefInUse(ctx context.Context, audioRef string, excludeTrackID ids.TrackId) (bool, error) {
	r0, err := l.store.AudioRefInUse(ctx, audioRef, excludeTrackID)
	if err != nil {
		return r0, fmt.Errorf("audio ref in use: %w", err)
	}
	return r0, nil
}

func (l *LibraryTracks) Requeue(ctx context.Context, id ids.TrackId) error {
	if err := l.store.Requeue(ctx, id); err != nil {
		return fmt.Errorf("requeue: %w", err)
	}
	return nil
}

func (l *LibraryTracks) RequeueStep(trackIDs []ids.TrackId) database.Step {
	return database.StepOf(l.store.RequeueStep(trackIDs))
}

func (l *LibraryTracks) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*download.TrackSnapshot, error) {
	track, err := l.store.GetByID(ctx, id, userId)
	if errors.Is(err, library.ErrTrackNotFound) {
		return nil, download.ErrTrackNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get by id: %w", err)
	}
	if track == nil {
		return nil, download.ErrTrackNotFound
	}
	return snapshotOf(track), nil
}

func snapshotOf(track *library.Track) *download.TrackSnapshot {
	snapshot := catalogFactsOf(track)
	snapshot.AudioRef = track.AudioRef()
	snapshot.AudioSourceURL = track.AudioSourceURL()
	snapshot.StoredDuration = track.Duration()
	snapshot.Evidence = track.AcquisitionEvidence()
	snapshot.Status = track.DownloadStatus()
	snapshot.Streamable = track.IsStreamable()
	snapshot.Version = track.Version()
	return snapshot
}

func catalogFactsOf(track *library.Track) *download.TrackSnapshot {
	return &download.TrackSnapshot{
		ID:              track.ID(),
		UserId:          track.UserId(),
		Title:           track.Title(),
		Artist:          track.Artist(),
		Album:           track.Album(),
		CatalogDuration: track.CatalogDuration(),
		CatalogMBID:     mbidText(track.CatalogMBID()),
		CatalogExplicit: track.CatalogExplicit(),
		CatalogSources:  snapshotSources(track.CatalogSources()),
		ISRC:            track.ISRC(),
		Year:            track.Year(),
		TrackNumber:     track.TrackNumber(),
		AlbumArtist:     track.AlbumArtist(),
		Genre:           track.Genre(),
	}
}

func mbidText(mbid *library.MBID) *download.MBID {
	if mbid == nil {
		return nil
	}
	text := download.MBID(*mbid)
	return &text
}

func snapshotSources(sources []library.CatalogSource) []download.CatalogSource {
	if len(sources) == 0 {
		return nil
	}
	out := make([]download.CatalogSource, len(sources))
	for i, s := range sources {
		out[i] = download.CatalogSource{Provider: s.Provider, ExternalID: download.ExternalID(s.ExternalID), URL: s.URL}
	}
	return out
}

func (l *LibraryTracks) Complete(ctx context.Context, id ids.TrackId, userId ids.UserId, fence download.ClaimNumber, c download.Completion) error {
	return l.loadAndUpdate(ctx, id, userId, fence, l.outbox.Stage(c.Events).Run, func(track *library.Track) error {
		return complete(ctx, track, c, l.source, l.now)
	})
}

func (l *LibraryTracks) EvidenceAccepted(c download.Completion) bool {
	return c.Evidence != nil && (&library.Track{}).SetAcquisitionConfidence(c.Confidence, c.Evidence) == nil
}

func complete(ctx context.Context, track *library.Track, c download.Completion, source ids.Source, now clock.Func) error {
	if err := settleAudio(track, c, source); err != nil {
		return err
	}
	track.SetDuration(c.Duration)
	recordMetadata(ctx, track, c)
	if err := relabel(ctx, track, c.Relabel, now); err != nil {
		return err
	}
	track.AdoptISRC(c.ISRC)
	recordLengthCheck(ctx, track, c.Duration)
	return nil
}

func relabel(ctx context.Context, track *library.Track, given *download.TrackLabel, now clock.Func) error {
	if given == nil {
		return nil
	}
	label := *given
	if label.Year != 0 && !isValidYear(label.Year, now) {
		slog.WarnContext(ctx, "acquisition.relabel_year_dropped", logging.KeyTrackID, track.ID().String(), "year", label.Year)
		label.Year = 0
	}
	oldMBID, oldTitle := "", track.Title()
	if track.CatalogMBID() != nil {
		oldMBID = string(*track.CatalogMBID())
	}
	if err := track.RelabelAsRecording(library.MBID(label.MBID), label.Title, label.Album, label.Year, label.ISRC, label.Duration, now); err != nil {
		return fmt.Errorf("relabel as recording: %w", err)
	}
	slog.InfoContext(ctx, "acquisition.track_relabelled",
		logging.KeyTrackID, track.ID().String(),
		"old_mbid", oldMBID, "new_mbid", *track.CatalogMBID(),
		"old_title", oldTitle, "new_title", track.Title())
	return nil
}

func isValidYear(year int, now clock.Func) bool {
	_, err := library.NewYear(year, now())
	return err == nil
}

func recordLengthCheck(ctx context.Context, track *library.Track, measured music.TrackLength) {
	if track.RecordAudioLength(measured) && track.AudioLengthMismatch() {
		slog.WarnContext(ctx, "acquisition.audio_length_mismatch",
			logging.KeyTrackID, track.ID().String(), "catalog_seconds", track.CatalogDuration().Seconds(), "audio_seconds", measured.Seconds())
	}
}

func settleAudio(track *library.Track, c download.Completion, source ids.Source) error {
	switch {
	case c.ReplaceAudio:
		if err := track.ReplaceAudio(c.AudioRef, source); err != nil {
			return fmt.Errorf("replace audio: %w", err)
		}
	default:
		if err := track.MarkReady(c.AudioRef, source); err != nil {
			return fmt.Errorf("mark ready: %w", err)
		}
	}
	return nil
}

func recordMetadata(ctx context.Context, track *library.Track, c download.Completion) {
	track.SetDownloadProvenance(c.Provenance)
	if c.SourceURL != "" {
		track.SetAudioSource(c.SourceURL)
	}
	if c.Evidence == nil {
		return
	}
	if err := track.SetAcquisitionConfidence(c.Confidence, c.Evidence); err != nil {
		slog.WarnContext(ctx, "acquisition.confidence_rejected",
			logging.KeyTrackID, track.ID().String(), "confidence", c.Confidence, logging.KeyError, redact.LogError(err))
	}
}

func (l *LibraryTracks) Fail(ctx context.Context, id ids.TrackId, userId ids.UserId, fence download.ClaimNumber, reason string) error {
	return l.loadAndUpdate(ctx, id, userId, fence, database.NoTxWork, func(track *library.Track) error {
		return track.FailAcquisition(reason)
	})
}

func (l *LibraryTracks) RevertAt(ctx context.Context, snapshot download.TrackSnapshot) error {
	track, err := l.store.GetByID(ctx, snapshot.ID, snapshot.UserId)
	if errors.Is(err, library.ErrTrackNotFound) {
		return download.ErrTrackNotFound
	}
	if err != nil {
		return fmt.Errorf("get track: %w", err)
	}
	if track.Version() != snapshot.Version {
		return fmt.Errorf("revert to pending: %w", library.ErrTrackVersionConflict)
	}
	if err := track.RevertToPending(l.now); err != nil {
		return fmt.Errorf("revert to pending: %w", err)
	}
	if err := l.store.Update(ctx, track, snapshot.Version); err != nil {
		return fmt.Errorf("revert to pending: %w", err)
	}
	return nil
}

func (l *LibraryTracks) loadAndUpdate(ctx context.Context, id ids.TrackId, userId ids.UserId, fence download.ClaimNumber, alongside database.TxWork, mutate func(*library.Track) error) error {
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		lastErr = l.attempt(ctx, id, userId, fence, alongside, mutate)
		if !errors.Is(lastErr, library.ErrTrackVersionConflict) {
			return lastErr
		}
	}
	return fmt.Errorf("update track: exhausted %d CAS attempts: %w", maxAttempts, lastErr)
}

func (l *LibraryTracks) attempt(ctx context.Context, id ids.TrackId, userId ids.UserId, fence download.ClaimNumber, alongside database.TxWork, mutate func(*library.Track) error) error {
	track, err := l.store.GetByID(ctx, id, userId)
	if errors.Is(err, library.ErrTrackNotFound) {
		return download.ErrTrackNotFound
	}
	if err != nil {
		return fmt.Errorf("get track: %w", err)
	}
	if leaseSuperseded(fence, track.AcquisitionFence()) {
		return fmt.Errorf("track %s claimed by fence %d, caller holds %d: %w", id, track.AcquisitionFence(), fence, download.ErrLeaseLost)
	}
	expectedVersion := track.Version()
	if err := mutate(track); err != nil {
		return err
	}
	return l.writeFenced(ctx, track, expectedVersion, fence, alongside)
}

func (l *LibraryTracks) writeFenced(ctx context.Context, track *library.Track, expectedVersion int, fence download.ClaimNumber, alongside database.TxWork) error {
	err := l.store.UpdateFenced(ctx, track, expectedVersion, int(fence), alongside)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, library.ErrTrackFenceSuperseded):
		return fmt.Errorf("%w: %w", download.ErrLeaseLost, err)
	case errors.Is(err, library.ErrTrackNotFound):
		return download.ErrTrackNotFound
	default:
		return fmt.Errorf("update track: %w", err)
	}
}

func leaseSuperseded(held download.ClaimNumber, current int) bool {
	return held > 0 && current > 0 && current != int(held)
}
