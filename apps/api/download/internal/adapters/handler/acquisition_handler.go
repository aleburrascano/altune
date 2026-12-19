package handler

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/httpserver"
	"altune/api/shared/ids"
	"altune/api/shared/requestuser"
	"context"
	"errors"
	"fmt"
	"net/http"
)

type trackAdmission interface {
	Admit(ctx context.Context, track *core.TrackSnapshot, schedule func() (core.ScheduleOutcome, error)) (core.Admission, error)
}

type acquisitionCommand struct {
	trackRepo ports.LibraryTracks
	admission trackAdmission
	schedule  func(ctx context.Context, userId ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error)
}

func (c acquisitionCommand) serve(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)
	track, err := c.requestedTrack(r, userId)
	if err != nil {
		httpserver.HandleServiceError(w, r, err)
		return
	}

	ctx := r.Context()
	schedule := func() (core.ScheduleOutcome, error) { return c.schedule(ctx, userId, track.ID) }
	admission, err := c.admission.Admit(ctx, track, schedule)
	if err != nil {
		httpserver.HandleServiceError(w, r, MapError(err))
		return
	}
	if refusal := RefusalOf(admission); refusal != nil {
		httpserver.HandleServiceError(w, r, refusal)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}

func (c acquisitionCommand) requestedTrack(r *http.Request, userId ids.UserId) (*core.TrackSnapshot, error) {
	trackId, err := ids.ParseTrackId(httpserver.URLParam(r, "trackId"))
	if err != nil {
		return nil, errInvalidTrackID
	}
	track, err := c.trackRepo.Get(r.Context(), trackId, userId)
	if errors.Is(err, core.ErrTrackNotFound) {
		return nil, MapError(err)
	}
	if err != nil {
		return nil, fmt.Errorf("get track %s: %w", trackId, err)
	}
	return track, nil
}

type replaceScheduler interface {
	ScheduleReplace(ctx context.Context, userId ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error)
}

type ReacquireHandler struct {
	trackRepo ports.LibraryTracks
	scheduler replaceScheduler
	admission trackAdmission
}

func NewReacquireHandler(trackRepo ports.LibraryTracks, scheduler replaceScheduler, admission trackAdmission) *ReacquireHandler {
	return &ReacquireHandler{
		trackRepo: trackRepo,
		scheduler: scheduler,
		admission: admission,
	}
}

func (h *ReacquireHandler) HandleReacquire(w http.ResponseWriter, r *http.Request) {
	acquisitionCommand{
		trackRepo: h.trackRepo,
		admission: h.admission,
		schedule: func(ctx context.Context, userId ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error) {
			return h.scheduler.ScheduleReplace(ctx, userId, trackId)
		},
	}.serve(w, r)
}

type acquisitionScheduler interface {
	Schedule(ctx context.Context, userId ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error)
}

type RetryHandler struct {
	trackRepo ports.LibraryTracks
	scheduler acquisitionScheduler
	admission trackAdmission
}

func NewRetryHandler(
	trackRepo ports.LibraryTracks,
	scheduler acquisitionScheduler,
	admission trackAdmission,
) *RetryHandler {
	return &RetryHandler{
		trackRepo: trackRepo,
		scheduler: scheduler,
		admission: admission,
	}
}

func (h *RetryHandler) HandleRetryAcquisition(w http.ResponseWriter, r *http.Request) {
	acquisitionCommand{
		trackRepo: h.trackRepo,
		admission: h.admission,
		schedule: func(ctx context.Context, userId ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error) {
			return h.scheduler.Schedule(ctx, userId, trackId)
		},
	}.serve(w, r)
}
