package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	eventcore "altune/api/search/internal/core/event"
	favoritecore "altune/api/search/internal/core/favorite"
	apierror "altune/api/shared/apierror"
	"errors"
	"testing"
)

func TestCodedErrors_PinCodeKindAndMessage(t *testing.T) {
	cases := []struct {
		name     string
		err      error
		wantKind apierror.Kind
		wantCode string
		wantMsg  string
	}{
		{"rate limited", handler.ErrRateLimited, apierror.KindRateLimited, "discovery.rate_limited", "too many requests, try again later"},
		{"favorites full, limit 0", handler.MapError(favoritecore.NewFavoritesFullError(0)), apierror.KindConflict, "discovery.favorites_full", "favorites are full: at most 0 per account"},
		{"favorites full, real limit", handler.MapError(favoritecore.NewFavoritesFullError(1000)), apierror.KindConflict, "discovery.favorites_full", "favorites are full: at most 1000 per account"},
		{"invalid favorite, empty", handler.MapError(favoritecore.NewInvalidFavoriteError("")), apierror.KindInvalid, "discovery.invalid_favorite", "Invalid favorite"},
		{"invalid favorite, message", handler.MapError(favoritecore.NewInvalidFavoriteError("favorite needs a title")), apierror.KindInvalid, "discovery.invalid_favorite", "favorite needs a title"},
		{"invalid event, empty", handler.MapError(eventcore.NewInvalidEventError("")), apierror.KindInvalid, "discovery.invalid_event", "Invalid search event"},
		{"invalid event, message", handler.MapError(eventcore.NewInvalidEventError("event_id must be a non-nil UUID")), apierror.KindInvalid, "discovery.invalid_event", "event_id must be a non-nil UUID"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var coded *apierror.CodedError
			if !errors.As(tc.err, &coded) {
				t.Fatalf("%v is not coded", tc.err)
			}
			if coded.Code().Kind() != tc.wantKind {
				t.Errorf("kind = %s, want %s", coded.Code().Kind(), tc.wantKind)
			}
			if coded.Code().String() != tc.wantCode {
				t.Errorf("code = %q, want %q", coded.Code(), tc.wantCode)
			}
			if coded.Error() != tc.wantMsg {
				t.Errorf("message = %q, want %q", coded.Error(), tc.wantMsg)
			}
		})
	}
}

func TestCodedError_LookAlikeIsNotMatched(t *testing.T) {
	var coded *apierror.CodedError
	if errors.As(errors.New("discovery.invalid_event"), &coded) {
		t.Fatal("a plain error was matched as a CodedError")
	}
}
