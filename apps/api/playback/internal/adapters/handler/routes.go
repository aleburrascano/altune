package handler

import (
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/service"
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/requestuser"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type QueueHandler struct {
	svc     *service.QueueService
	limiter func(http.Handler) http.Handler
}

var (
	ErrCollaboratorRequired = errors.New("handler: a required collaborator is missing")
	ErrClockRequired        = errors.New("handler: the queue handler requires a clock")
)

func NewQueueHandler(svc *service.QueueService, limit QueueSaveLimit, now clock.Func, metrics ports.RateLimitMetrics) (*QueueHandler, error) {
	switch {
	case svc == nil:
		return nil, fmt.Errorf("NewQueueHandler: the queue service: %w", ErrCollaboratorRequired)
	case now == nil:
		return nil, fmt.Errorf("NewQueueHandler: %w", ErrClockRequired)
	case metrics == nil:
		return nil, fmt.Errorf("NewQueueHandler: the rate limit metrics: %w", ErrCollaboratorRequired)
	}
	return &QueueHandler{svc: svc, limiter: newUserRateLimiter(limit, now, metrics)}, nil
}

func MustNewQueueHandler(svc *service.QueueService, limit QueueSaveLimit, now clock.Func, metrics ports.RateLimitMetrics) *QueueHandler {
	h, err := NewQueueHandler(svc, limit, now, metrics)
	if err != nil {
		panic(err)
	}
	return h
}

type Routes struct {
	queue *QueueHandler
}

func NewRoutes(queue *QueueHandler) Routes {
	return Routes{queue: queue}
}

func (rt Routes) Bounded(r chi.Router) {
	r.Mount("/playback", rt.queue.Routes())
}

func (rt Routes) LongLived(chi.Router) {}

func (h *QueueHandler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Use(httpserver.UnavailableAs(apierror.CodePlaybackUnavailable))
	user, limited := apispec.Auth(apispec.AuthUser), apispec.Rate(rateQueueState)
	natural := apispec.Write(apispec.WriteNatural)
	apispec.Put(r.With(h.limiter), "/queue-state", h.handleSave, user, limited, natural,
		apispec.Body[saveQueueRequest](), apispec.Status(http.StatusNoContent), writeErrors())
	apispec.Put(r.With(h.limiter), "/queue-state/position", h.handleSavePosition, user, limited, natural,
		apispec.Body[saveQueuePositionRequest](), apispec.Status(http.StatusNoContent), positionErrors())
	apispec.Get(r.With(h.limiter), "/queue-state", h.handleGet, user, limited,
		apispec.Returns[queueStateResponse](http.StatusOK), readErrors())
	apispec.Delete(r, "/queue-state", h.handleForget, user, apispec.Rate(apispec.RateNone), natural,
		apispec.Status(http.StatusNoContent), apispec.Errors(apierror.CodeInternal, apierror.CodePlaybackUnavailable))
	return r
}

func readErrors() apispec.Option {
	return apispec.Errors(apierror.CodeInternal, apierror.CodePlaybackRateLimited, apierror.CodePlaybackUnavailable)
}

func positionErrors() apispec.Option {
	return apispec.Errors(
		apierror.CodeInternal,
		apierror.CodeRequestInvalid,
		apierror.CodeRequestTooLarge,
		apierror.CodePlaybackRateLimited,
		apierror.CodePlaybackUnavailable,
		apierror.CodePlaybackStaleQueueWrite,
		apierror.CodePlaybackQueuePositionMismatch,
		apierror.CodePlaybackPositionMsNegative,
		apierror.CodePlaybackCurrentIdxOutOfRange,
		apierror.CodePlaybackCurrentTrackIDMissing,
		apierror.CodePlaybackStringTooLong,
		apierror.CodePlaybackStringContainsNul,
		apierror.CodePlaybackMalformedTrackID,
	)
}

func writeErrors() apispec.Option {
	return apispec.Errors(
		apierror.CodeInternal,
		apierror.CodeRequestInvalid,
		apierror.CodeRequestTooLarge,
		apierror.CodePlaybackRateLimited,
		apierror.CodePlaybackUnavailable,
		apierror.CodePlaybackStaleQueueWrite,
		apierror.CodePlaybackQueuePositionMismatch,
		apierror.CodePlaybackPositionMsNegative,
		apierror.CodePlaybackQueueTooLong,
		apierror.CodePlaybackStringTooLong,
		apierror.CodePlaybackStringContainsNul,
		apierror.CodePlaybackCurrentIdxOutOfRange,
		apierror.CodePlaybackCurrentTrackIDMissing,
		apierror.CodePlaybackUnknownRepeatMode,
		apierror.CodePlaybackUnknownSourceKind,
		apierror.CodePlaybackUnrecognizedSourceID,
		apierror.CodePlaybackMalformedTrackID,
		apierror.CodePlaybackNaturalOrderMismatch,
	)
}

func (h *QueueHandler) handleSave(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	var body saveQueueRequest
	if !httpserver.DecodeJSON(w, r, &body) {
		return
	}

	if body.Source != nil && body.Source.Kind == "" {
		writeQueueError(w, r, domain.UnknownSourceKindError(""))
		return
	}

	err := h.svc.Save(r.Context(), userId, service.SaveQueueStateInput{
		TrackIds:       body.TrackIds,
		CurrentIdx:     body.CurrentIdx,
		PositionMs:     body.PositionMs,
		Shuffled:       body.Shuffled,
		RepeatMode:     body.RepeatMode,
		Source:         sourceFromDTO(body.Source),
		LegacySourceId: body.SourceId,
		NaturalOrder:   body.NaturalOrder,
	})
	if err != nil {
		writeQueueError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *QueueHandler) handleSavePosition(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	var body saveQueuePositionRequest
	if !httpserver.DecodeJSON(w, r, &body) {
		return
	}

	err := h.svc.SavePosition(r.Context(), userId, service.SaveQueuePositionInput{
		CurrentIdx:     body.CurrentIdx,
		CurrentTrackId: body.CurrentTrackId,
		PositionMs:     body.PositionMs,
	})
	if err != nil {
		writeQueueError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *QueueHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	view, err := h.svc.ResumeView(r.Context(), userId)
	if err != nil {
		writeQueueError(w, r, err)
		return
	}

	w.Header().Set("Cache-Control", httpserver.CacheControlPrivateNoStore)
	httpserver.WriteJSON(w, http.StatusOK, toResponse(view))
}

func (h *QueueHandler) handleForget(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	if err := h.svc.Forget(r.Context(), userId); err != nil {
		writeQueueError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
