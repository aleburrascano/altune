package downloadtest_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/domain"
	"altune/api/shared/music"
	"slices"
	"testing"
)

const (
	cureStudioMBID = "2b2af12b-48f1-444e-8591-cacb9f88f02a"
	cureLiveMBID   = "95ccd64c-5b38-43e0-827d-bb14b271372a"
)

var (
	cureStudioFacts = domain.RecordingFacts{
		MBID: cureStudioMBID, Title: "Boys Don\u2019t Cry", Artists: []string{"The Cure"}, Duration: music.KnownTrackLength(157.306),
	}
	drinkingQuery = music.RecordingIdentity{Title: "Drinking in L.A.", Artist: "Bran Van 3000", ISRC: "CAA509814003"}
)

func TestRecordedResolver_ServesThePinnedFactsForThePinnedMBIDAlone(t *testing.T) {
	resolver := downloadtest.RecordedResolver(nil, nil, &cureStudioFacts)

	facts, found, err := resolver.RecordingByMBID(t.Context(), cureStudioMBID)
	if err != nil || !found || facts.Duration != cureStudioFacts.Duration {
		t.Errorf("pinned mbid = %+v, %v, %v; want the recorded facts", facts, found, err)
	}
	if _, found, _ := resolver.RecordingByMBID(t.Context(), cureLiveMBID); found {
		t.Error("another mbid must not be served the pinned facts")
	}
	if _, found, _ := downloadtest.RecordedResolver(nil, nil, nil).RecordingByMBID(t.Context(), cureStudioMBID); found {
		t.Error("a recording with no pin must serve no facts")
	}
}

func TestRecordedResolver_ResolvesFromTheRecordedSearchAndISRCAnswers(t *testing.T) {
	hits := []music.RecordingIdentity{{Title: "Drinking in L.A.", Artist: "Bran Van 3000", ISRC: "CAA509814003", RecordingMBID: "remix-mbid", DurationSeconds: 236}}
	isrc := []domain.ISRCRecording{{MBID: "album-version", Duration: music.KnownTrackLength(237)}}

	identity, err := downloadtest.RecordedResolver(hits, isrc, nil).Resolve(t.Context(), drinkingQuery)

	if err != nil || identity.MBID != "album-version" || !slices.Equal(identity.MBIDs, []domain.MBID{"album-version"}) {
		t.Errorf("identity %+v, err %v; want the recorded ISRC recording to anchor the recorded search hit", identity, err)
	}
	if hits[0].RecordingMBID != "remix-mbid" || isrc[0].MBID != "album-version" {
		t.Errorf("recorded answers changed under the resolver: %+v %+v", hits, isrc)
	}
}
