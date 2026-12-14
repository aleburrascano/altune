package musicbrainz_test

import (
	"altune/api/search/internal/adapters/musicbrainz"
	"altune/api/search/internal/domain"
	"errors"
	"net/http"
	"testing"
)

func recordingFacts(t *testing.T, status int) *musicbrainz.MusicBrainzRecordingFacts {
	t.Helper()
	return musicbrainz.NewMusicBrainzRecordingFacts(workServer(t, status))
}

func mbRecording(mbid string) domain.SourceRef {
	return domain.SourceRef{Provider: domain.ProviderMusicBrainz, ExternalID: domain.ProviderExternalID(mbid), Kind: domain.ResultKindTrack}
}

func TestMusicBrainzRecordingFacts_ReturnsTheRecordingsIsrcs(t *testing.T) {
	facts, err := recordingFacts(t, http.StatusOK).Fetch(t.Context(), mbRecording(classicVersionMBID))

	if err != nil || len(facts.ISRCs) != 1 || facts.ISRCs[0] != "IETLH2500023" {
		t.Fatalf("Fetch = (%+v, %v), want the recording's ISRCs", facts, err)
	}
}

func TestMusicBrainzRecordingFacts_ARecordingMusicBrainzDoesNotKnowHasNoFacts(t *testing.T) {
	facts, err := recordingFacts(t, http.StatusOK).Fetch(t.Context(), mbRecording(classicDupMBID))

	if err != nil || !facts.Empty() {
		t.Fatalf("Fetch = (%+v, %v), want no facts and no error", facts, err)
	}
}

func TestMusicBrainzRecordingFacts_FailsOnAServerError(t *testing.T) {
	if _, err := recordingFacts(t, http.StatusInternalServerError).Fetch(t.Context(), mbRecording(classicVersionMBID)); err == nil {
		t.Fatal("Fetch on a 5xx returned no error")
	}
}

func TestMusicBrainzRecordingFacts_RefusesAnItemItDoesNotServe(t *testing.T) {
	other := domain.SourceRef{Provider: domain.ProviderDeezer, ExternalID: "1", Kind: domain.ResultKindTrack}

	_, err := recordingFacts(t, http.StatusOK).Fetch(t.Context(), other)

	if !errors.Is(err, domain.ErrNoFactFetcher) {
		t.Fatalf("Fetch of a deezer track = %v, want ErrNoFactFetcher", err)
	}
}
