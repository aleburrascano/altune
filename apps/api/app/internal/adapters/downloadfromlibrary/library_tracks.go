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
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
)

const maxAttempts = 5

type TrackStore interface {
	GetByID(ctx context.Context, id library.TrackId, userId ids.UserId) (*library.Track, error)
	ListByIDs(ctx context.Context, userId ids.UserId, trackIDs []library.TrackId) ([]*library.Track, error)
	Update(ctx context.Context, track *library.Track, expectedVersion int) error
	UpdateFenced(ctx context.Context, track *library.Track, guard library.WriteGuard, alongside database.TxWork) error
	AudioRefInUse(ctx context.Context, audioRef string, excludeTrackID library.TrackId) (bool, error)
	Requeue(ctx context.Context, id library.TrackId) error
	RequeueStep(trackIDs []library.TrackId) database.TxWork
	RefuseAcquisition(ctx context.Context, id library.TrackId, userId ids.UserId, fence int) error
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

type Deps struct {
	Store  TrackStore
	Now    clock.Func
	IDs    ids.Source
	Outbox EventStager
}

func NewLibraryTracks(d Deps) *LibraryTracks {
	if d.Now == nil {
		panic("downloadfromlibrary: NewLibraryTracks requires a clock")
	}
	if d.IDs == nil {
		panic("downloadfromlibrary: NewLibraryTracks requires an id source")
	}
	if d.Outbox == nil {
		panic("downloadfromlibrary: NewLibraryTracks requires an event outbox, or a completion's pipeline events are lost with a crash")
	}
	return &LibraryTracks{store: d.Store, now: d.Now, source: d.IDs, outbox: d.Outbox}
}

func (l *LibraryTracks) AudioRefInUse(ctx context.Context, audioRef download.AudioRef, excludeTrackID ids.TrackId) (bool, error) {
	r0, err := l.store.AudioRefInUse(ctx, string(audioRef), excludeTrackID)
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

func (l *LibraryTracks) NamesOf(ctx context.Context, userID ids.UserId, trackIDs []ids.TrackId) (map[ids.TrackId]download.TrackName, error) {
	tracks, err := l.store.ListByIDs(ctx, userID, trackIDs)
	if err != nil {
		return nil, fmt.Errorf("list by ids: %w", err)
	}
	names := make(map[ids.TrackId]download.TrackName, len(tracks))
	for _, track := range tracks {
		names[track.ID()] = download.TrackName{Title: track.Title(), Artist: track.Artist()}
	}
	return names, nil
}

func snapshotOf(track *library.Track) *download.TrackSnapshot {
	snapshot := catalogFactsOf(track)
	snapshot.AudioRef = textAs[download.AudioRef](track.AudioRef())
	snapshot.AudioSourceURL = track.AudioSourceURL()
	snapshot.StoredDuration = track.Duration()
	snapshot.Evidence = download.ReadEvidence(track.AcquisitionEvidence())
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
		CatalogMBID:     textAs[download.MBID](track.CatalogMBID()),
		CatalogExplicit: track.CatalogExplicit(),
		CatalogSources:  snapshotSources(track.CatalogSources()),
		ISRC:            textAs[download.ISRC](track.ISRC()),
		Year:            track.Year(),
		TrackNumber:     track.TrackNumber(),
		AlbumArtist:     track.AlbumArtist(),
		Genre:           track.Genre(),
	}
}

func textAs[To, From ~string](text *From) *To {
	if text == nil {
		return nil
	}
	typed := To(*text)
	return &typed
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

func (l *LibraryTracks) Complete(ctx context.Context, claim download.TrackClaim, c download.Completion) error {
	return l.loadAndUpdate(ctx, claim, l.outbox.Stage(c.Events).Run, func(track *library.Track) error {
		return l.complete(ctx, track, c)
	})
}

func (l *LibraryTracks) EvidenceAccepted(c download.Completion) bool {
	stored, err := storedEvidenceOf(c.Evidence)
	return err == nil && stored != nil && (&library.Track{}).SetAcquisitionConfidence(c.Confidence, stored) == nil
}

func storedEvidenceOf(evidence *download.AcquisitionEvidence) (json.RawMessage, error) {
	if evidence == nil {
		return nil, nil
	}
	stored, err := download.WriteEvidence(*evidence)
	if err != nil {
		return nil, fmt.Errorf("store the acquisition evidence: %w", err)
	}
	return stored, nil
}

func (l *LibraryTracks) complete(ctx context.Context, track *library.Track, c download.Completion) error {
	evidence, err := storedEvidenceOf(c.Evidence)
	if err != nil {
		return err
	}
	if err := settleAudio(track, c, l.source); err != nil {
		return err
	}
	track.SetDuration(c.Duration)
	recordMetadata(ctx, track, c, evidence)
	if err := relabel(ctx, track, c.Relabel, l.now); err != nil {
		return err
	}
	track.AdoptISRC(string(c.ISRC))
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
	if err := track.RelabelAsRecording(library.MBID(label.MBID), label.Title, label.Album, label.Year, string(label.ISRC), label.Duration, now); err != nil {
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
		if err := track.ReplaceAudio(string(c.AudioRef), source); err != nil {
			return fmt.Errorf("replace audio: %w", err)
		}
	default:
		if err := track.MarkReady(string(c.AudioRef), source); err != nil {
			return fmt.Errorf("mark ready: %w", err)
		}
	}
	return nil
}

func recordMetadata(ctx context.Context, track *library.Track, c download.Completion, evidence json.RawMessage) {
	track.SetDownloadProvenance(c.Provenance)
	if c.SourceURL != "" {
		track.SetAudioSource(c.SourceURL)
	}
	if evidence == nil {
		return
	}
	if err := track.SetAcquisitionConfidence(c.Confidence, evidence); err != nil {
		slog.WarnContext(ctx, "acquisition.confidence_rejected",
			logging.KeyTrackID, track.ID().String(), "confidence", c.Confidence, logging.KeyError, redact.LogError(err))
	}
}

func (l *LibraryTracks) Fail(ctx context.Context, claim download.TrackClaim, reason string) error {
	return l.loadAndUpdate(ctx, claim, database.NoTxWork, func(track *library.Track) error {
		return track.FailAcquisition(reason)
	})
}

func (l *LibraryTracks) Refuse(ctx context.Context, claim download.TrackClaim) error {
	return writeOutcome(l.store.RefuseAcquisition(ctx, claim.TrackID, claim.UserID, libraryFence(claim.Number)))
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
	err = l.store.Update(ctx, track, snapshot.Version)
	if errors.Is(err, library.ErrTrackNotFound) {
		return download.ErrTrackNotFound
	}
	if err != nil {
		return fmt.Errorf("revert to pending: %w", err)
	}
	return nil
}

func (l *LibraryTracks) loadAndUpdate(ctx context.Context, claim download.TrackClaim, alongside database.TxWork, mutate func(*library.Track) error) error {
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		lastErr = l.attempt(ctx, claim, alongside, mutate)
		if !errors.Is(lastErr, library.ErrTrackVersionConflict) {
			return lastErr
		}
	}
	return fmt.Errorf("update track: exhausted %d CAS attempts: %w", maxAttempts, lastErr)
}

func (l *LibraryTracks) attempt(ctx context.Context, claim download.TrackClaim, alongside database.TxWork, mutate func(*library.Track) error) error {
	track, err := l.store.GetByID(ctx, claim.TrackID, claim.UserID)
	if errors.Is(err, library.ErrTrackNotFound) {
		return download.ErrTrackNotFound
	}
	if err != nil {
		return fmt.Errorf("get track: %w", err)
	}
	if err := claim.Number.CheckAgainst(download.ClaimNumber(track.AcquisitionFence())); err != nil {
		return fmt.Errorf("write track %s: %w", claim.TrackID, err)
	}
	expectedVersion := track.Version()
	if err := mutate(track); err != nil {
		return err
	}
	return writeOutcome(l.store.UpdateFenced(ctx, track, library.WriteGuard{Version: expectedVersion, Fence: libraryFence(claim.Number)}, alongside))
}

func writeOutcome(err error) error {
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

func libraryFence(number download.ClaimNumber) int {
	const unfenced = 0
	if number == download.NoClaim {
		return unfenced
	}
	return int(number)
}
