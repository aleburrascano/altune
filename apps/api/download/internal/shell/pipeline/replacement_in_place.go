package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/redact"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

type Finding struct {
	Verdict     string
	Fingerprint core.FingerprintResult
	Basis       string
	Score       float64
	Lowers      bool

	BitErrorRate float64
}

func (f Finding) Answered() bool { return f.Fingerprint != core.FingerprintSilent }

type InPlaceProbe interface {
	CheckInPlace(ctx context.Context, track *core.TrackSnapshot) (Finding, error)
}

type inPlaceRechecker struct {
	ledger   ports.LibraryTracks
	evidence ports.EvidenceCodec
	inPlace  InPlace
}

func (r *inPlaceRechecker) inPlaceEvidenceOf(raw json.RawMessage) core.InPlaceEvidence {
	stored, err := r.evidence.DecodeInPlace(raw)
	if err != nil || (!stored.Grade.IsKnown() && !stored.Grade.IsBestAvailable()) {
		stored.Grade = core.Ungraded
	}
	return stored
}

type pacer struct {
	mu    sync.Mutex
	next  time.Time
	every time.Duration
	now   clock.Func
	sleep clock.Sleeper
}

func (p *pacer) wait(ctx context.Context) error {
	p.mu.Lock()
	now := p.now()
	turn := now
	if p.next.After(turn) {
		turn = p.next
	}
	p.next = turn.Add(p.every)
	p.mu.Unlock()
	if err := p.sleep(ctx, turn.Sub(now)); err != nil {
		return fmt.Errorf("wait for an in-place check slot: %w", err)
	}
	return nil
}

type inPlaceCheck struct {
	checker  InPlaceProbe
	recorder ports.InPlaceStore
	pacer    *pacer
}

func (c *inPlaceCheck) waitForSlot(ctx context.Context) error { return c.pacer.wait(ctx) }

func (c *inPlaceCheck) check(ctx context.Context, track *core.TrackSnapshot) (Finding, error) {
	r0, err := c.checker.CheckInPlace(ctx, track)
	if err != nil {
		return r0, fmt.Errorf("check in place: %w", err)
	}
	return r0, nil
}

func (c *inPlaceCheck) noteError(ctx context.Context, trackID ids.TrackId) (int, error) {
	return c.recorder.NoteInPlaceError(ctx, trackID)
}

func (c *inPlaceCheck) record(ctx context.Context, trackID ids.TrackId, record core.InPlaceRecord) (bool, error) {
	return c.recorder.RecordInPlace(ctx, trackID, record)
}

var ErrMissingInPlacePort = errors.New("download: an in-place check needs a checker, a recorder, a clock and a sleeper")

type InPlace struct {
	check  *inPlaceCheck
	chosen bool
}

func NoInPlaceCheck() InPlace { return InPlace{chosen: true} }

func (i InPlace) enabled() bool { return i.check != nil }

type InPlacePorts struct {
	Checker  InPlaceProbe
	Recorder ports.InPlaceStore
	Now      clock.Func
	Sleep    clock.Sleeper
}

func InPlaceCheckOf(p InPlacePorts, perHour int) (InPlace, error) {
	if p.Checker == nil || p.Recorder == nil || p.Now == nil || p.Sleep == nil {
		return InPlace{}, ErrMissingInPlacePort
	}
	every := time.Hour / time.Duration(max(perHour, 1))
	return InPlace{check: &inPlaceCheck{checker: p.Checker, recorder: p.Recorder, pacer: &pacer{every: every, now: p.Now, sleep: p.Sleep}}, chosen: true}, nil
}

func isUserUpload(track *core.TrackSnapshot) bool {
	return track.AudioSourceURL == nil || *track.AudioSourceURL == ""
}

func (r *inPlaceRechecker) isUnchecked(track *core.TrackSnapshot) bool {
	return r.inPlace.enabled() && r.inPlaceEvidenceOf(track.Evidence).InPlaceGeneration < core.PipelineGeneration
}

type inPlaceOutcome struct {
	grade   core.Grade
	settled bool
}

func (r *inPlaceRechecker) recheckedGrade(ctx context.Context, track *core.TrackSnapshot, stored core.InPlaceEvidence, current core.Grade) (core.Grade, bool, error) {
	if !r.isUnchecked(track) {
		return current, false, nil
	}
	checked, err := r.checkInPlace(ctx, track, stored)
	if err != nil || checked.settled {
		return current, true, err
	}
	return checked.grade, false, nil
}

func (r *inPlaceRechecker) checkInPlace(ctx context.Context, track *core.TrackSnapshot, stored core.InPlaceEvidence) (inPlaceOutcome, error) {
	if err := r.inPlace.check.waitForSlot(ctx); err != nil {
		return inPlaceOutcome{}, err
	}
	finding, err := r.inPlace.check.check(ctx, track)
	if err != nil {
		return r.failedCheck(ctx, track, stored, err)
	}
	return r.settleFinding(ctx, track, stored, finding)
}

const maxInPlaceErrors = 3

var errDeletedDuringCheck = fmt.Errorf("the track was deleted during its in-place check: %w", core.ErrLeaseLost)

func (r *inPlaceRechecker) failedCheck(ctx context.Context, track *core.TrackSnapshot, stored core.InPlaceEvidence, checkErr error) (inPlaceOutcome, error) {
	errCount, err := r.inPlace.check.noteError(ctx, track.ID)
	switch {
	case errors.Is(err, core.ErrTrackMissing):
		slog.InfoContext(ctx, "acquisition.track_missing", logging.KeyTrackID, track.ID.String())
		return inPlaceOutcome{}, errDeletedDuringCheck
	case err != nil:
		slog.ErrorContext(ctx, "acquisition.upgrade_in_place_failure_unrecorded",
			logging.KeyTrackID, track.ID.String(), logging.KeyError, redact.LogError(err))
	case errCount >= maxInPlaceErrors:
		slog.WarnContext(ctx, "acquisition.upgrade_in_place_given_up",
			logging.KeyTrackID, track.ID.String(), "failures", errCount, logging.KeyError, redact.LogError(checkErr))
		return r.settleFinding(ctx, track, stored, Finding{})
	}
	return inPlaceOutcome{}, fmt.Errorf("check track %s in place: %w", track.ID, checkErr)
}

func (r *inPlaceRechecker) settleFinding(ctx context.Context, track *core.TrackSnapshot, stored core.InPlaceEvidence, finding Finding) (inPlaceOutcome, error) {
	record := inPlaceVerdictOf(track, stored, finding)
	slog.InfoContext(ctx, "acquisition.upgrade_in_place",
		logging.KeyTrackID, track.ID.String(), "from", string(stored.Grade), "to", record.Grade,
		"verdict", finding.Verdict, "basis", finding.Basis,
		"user_upload", isUserUpload(track), "user_upload_mismatch", record.UserUploadMismatch)
	if err := r.recordInPlace(ctx, track, record); err != nil {
		return inPlaceOutcome{}, err
	}
	after := core.GradeAfterInPlace(stored.Grade, record)
	return inPlaceOutcome{grade: after, settled: isUserUpload(track) || after.IsTop()}, nil
}

func inPlaceVerdictOf(track *core.TrackSnapshot, stored core.InPlaceEvidence, finding Finding) core.InPlaceRecord {
	record := core.InPlaceRecord{
		AudioRef: *track.AudioRef, Generation: core.PipelineGeneration,
		Verdict: finding.Verdict, Basis: finding.Basis, Score: finding.Score, BitErrorRate: finding.BitErrorRate,
	}
	switch {
	case !finding.Answered():
		return record
	case isUserUpload(track):
		return userUploadVerdict(record, finding)
	}
	kind := stored.SourceKind
	if kind == "" {
		kind = core.FanUpload
	}
	record.Grade = string(core.GradeOf(finding.Fingerprint, music.ProvenanceBestEffort, kind))
	record.MayLower = finding.Lowers || finding.Fingerprint == core.FingerprintContradicts || finding.Fingerprint == core.FingerprintUnsupported
	return record
}

func userUploadVerdict(record core.InPlaceRecord, finding Finding) core.InPlaceRecord {
	switch finding.Fingerprint {
	case core.FingerprintMatches:
		record.Grade = string(core.GradeAUser)
	case core.FingerprintContradicts, core.FingerprintUnsupported:
		record.UserUploadMismatch = true
	case core.FingerprintSilent, core.FingerprintApproximates:
	}
	return record
}

func (r *inPlaceRechecker) recordInPlace(ctx context.Context, track *core.TrackSnapshot, record core.InPlaceRecord) error {
	recorded, err := r.inPlace.check.record(ctx, track.ID, record)
	if err != nil {
		return fmt.Errorf("record in-place verdict of track %s: %w", track.ID, err)
	}
	if recorded {
		return nil
	}
	if trackIsGone(ctx, r.ledger, core.AcquisitionJob{TrackID: track.ID, UserID: track.UserId}) {
		return errDeletedDuringCheck
	}
	slog.InfoContext(ctx, "acquisition.upgrade_in_place_file_changed", logging.KeyTrackID, track.ID.String())
	return nil
}
