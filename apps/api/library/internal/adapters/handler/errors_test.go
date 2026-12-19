package handler_test

import (
	"altune/api/library/internal/adapters/handler"
	"altune/api/library/internal/core"
	"altune/api/shared/apierror"
	"altune/api/shared/dbtest"
	"errors"
	"fmt"
	"testing"
)

func codeFor(t *testing.T, err error) *apierror.CodedError {
	t.Helper()
	var coded *apierror.CodedError
	if !errors.As(handler.MapError(err), &coded) {
		t.Fatalf("%v was not mapped to an apierror code", err)
	}
	return coded
}

func TestSentinelErrorCodes(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{core.ErrTrackNotFound, "catalog.track_not_found"},
		{core.ErrPlaylistNotFound, "catalog.playlist_not_found"},
		{core.ErrAudioNotAvailable, "catalog.audio_not_available"},
		{core.ErrAudioOrphaned, "catalog.audio_orphaned"},
		{core.ErrCatalogTemporarilyUnavailable, "catalog.temporarily_unavailable"},
		{core.ErrAudioTemporarilyUnavailable, "catalog.audio_temporarily_unavailable"},
		{core.ErrStorageStalled, "catalog.audio_temporarily_unavailable"},
		{core.ErrPlaylistFull, "catalog.playlist_full"},
		{core.ErrLibraryFull, "catalog.library_full"},
		{core.ErrTooManyPlaylists, "catalog.too_many_playlists"},
		{core.ErrTrackAlreadyInPlaylist, "catalog.track_already_in_playlist"},
		{core.ErrTrackIDsRequired, "catalog.track_ids_required"},
		{core.ErrBatchTooLarge, "catalog.batch_too_large"},
		{core.ErrInvalidTrackID, "catalog.invalid_track_id"},
		{core.ErrFeaturedArtistKeyRequired, "catalog.featured_artist_key_required"},
		{core.ErrInvalidDeezerID, "catalog.invalid_deezer_id"},
		{core.ErrBackfillInProgress, "catalog.backfill_in_progress"},
		{core.ErrBackfillCoolingDown, "catalog.backfill_cooling_down"},
	}
	for _, c := range cases {
		coded := codeFor(t, c.err)
		if got := coded.Code().String(); got != c.want {
			t.Errorf("%v: code = %q, want %q", c.err, got, c.want)
		}
		if got := coded.Error(); got != c.err.Error() {
			t.Errorf("%v: detail = %q, want the sentinel text", c.err, got)
		}
	}
}

func TestCatalogDomainErrorCodes(t *testing.T) {
	if got := codeFor(t, core.ErrTrackAlreadyInPlaylist).Code().String(); got != "catalog.track_already_in_playlist" {
		t.Errorf("ErrTrackAlreadyInPlaylist code: got %q", got)
	}
	invalid := core.NewValidationError("x")
	coded := codeFor(t, invalid)
	if got := coded.Code().String(); got != "catalog.validation_error" {
		t.Errorf("ValidationError code: got %q", got)
	}
	if coded.Error() != "x" {
		t.Errorf("ValidationError detail: got %q, want %q", coded.Error(), "x")
	}
}

func TestMapError_ValidationErrorsAreInvalidRequests(t *testing.T) {
	_ = dbtest.AssertValidationError(t, handler.MapError(core.NewValidationError("name required")))
	_ = dbtest.AssertValidationError(t, handler.MapError(fmt.Errorf("reorder: %w", core.ErrPlaylistChangedDuringReorder)))
}

func TestMapError_ThrottleErrorsKeepTheirKind(t *testing.T) {
	if got := codeFor(t, core.ErrBackfillCoolingDown).Code().Kind(); got != apierror.KindRateLimited {
		t.Errorf("cooling down kind = %v, want rate limited", got)
	}
	if got := codeFor(t, core.ErrBackfillInProgress).Code().Kind(); got != apierror.KindConflict {
		t.Errorf("in progress kind = %v, want conflict", got)
	}
}

func TestMapError_KeepsTheCauseReachableAndPassesUnknownErrorsThrough(t *testing.T) {
	wrapped := fmt.Errorf("delete track: %w", core.ErrTrackNotFound)
	if mapped := handler.MapError(wrapped); !errors.Is(mapped, core.ErrTrackNotFound) {
		t.Errorf("mapped error lost its cause: %v", mapped)
	}
	plain := errors.New("boom")
	if !errors.Is(handler.MapError(plain), plain) || errors.As(handler.MapError(plain), new(*apierror.CodedError)) {
		t.Error("an unknown error was rewritten, want it passed through for the 500 path")
	}
	reorder := fmt.Errorf("reorder: %w", core.ErrPlaylistChangedDuringReorder)
	if got := codeFor(t, reorder).Code().String(); got != "catalog.validation_error" {
		t.Errorf("ErrPlaylistChangedDuringReorder code = %q, want a validation error", got)
	}
}
