package downloadfromsearch_test

import (
	"altune/api/app/internal/adapters/downloadfromsearch"
	"altune/api/download"
	"altune/api/download/downloadtest"
	"altune/api/search/searchtest"
	"altune/api/shared/music"
	"errors"
	"testing"
)

const (
	queenVideo = "fJ9rUzIMcZQ"
	queenMBID  = "b1a9c0e9-d987-4042-ae91-78d6a3267d69"
	queenISRC  = "GBUM71029604"
)

var bohemianRhapsody = searchtest.FoundTrack{Title: "Bohemian Rhapsody", Artists: []string{"Queen"}, YouTube: queenVideo}

func linkedBohemianRhapsody() searchtest.FoundTrack {
	song := bohemianRhapsody
	song.MusicBrainz, song.ISRCs = queenMBID, []string{queenISRC}
	return song
}

func TestSearchRecordings_AFoundSongBeforeTheFillLinksItIsItsYouTubeVideoAlone(t *testing.T) {
	got, err := downloadfromsearch.NewSearch(searchtest.NewTracks(t, bohemianRhapsody)).SearchRecordings(t.Context(), "Queen Bohemian Rhapsody", 5)

	if err != nil || len(got) != 1 {
		t.Fatalf("SearchRecordings = %+v, %v; want one recording", got, err)
	}
	if got[0].Artist != "Queen" || got[0].RecordingMBID != "" || got[0].ISRC != "" || len(got[0].Sources) != 1 || got[0].Sources[0].ExternalID != queenVideo {
		t.Errorf("recording = %+v, want Queen's video with no MusicBrainz id or ISRC", got[0])
	}
}

func TestSearchRecordings_AFoundSongTheFillLinkedCarriesItsMusicBrainzIDAndISRC(t *testing.T) {
	got, err := downloadfromsearch.NewSearch(searchtest.NewTracks(t, linkedBohemianRhapsody())).SearchRecordings(t.Context(), "Queen Bohemian Rhapsody", 5)

	if err != nil || len(got) != 1 || got[0].RecordingMBID != queenMBID || got[0].ISRC != queenISRC {
		t.Errorf("SearchRecordings = %+v, %v; want the recording id %s and ISRC %s", got, err, queenMBID, queenISRC)
	}
}

func TestSearchRecordings_PassesAFindFailureThrough(t *testing.T) {
	boom := errors.New("youtube music down")

	got, err := downloadfromsearch.NewSearch(searchtest.NewFailingTracks(t, boom)).SearchRecordings(t.Context(), "q", 10)

	if !errors.Is(err, boom) || got != nil {
		t.Errorf("recordings %+v, err %v; want the find failure", got, err)
	}
}

func TestSearchRecordings_TheYouTubeVideoIsKeyedByAcquisitionsYouTubeProvider(t *testing.T) {
	resolver, err := download.NewRecordingResolver(download.RecordingResolverPorts{
		Search:      downloadfromsearch.NewSearch(searchtest.NewTracks(t, bohemianRhapsody)),
		ISRC:        download.NoopISRCLookup(),
		Recording:   download.NoopRecordingLookup(),
		Rerecording: download.NoopRerecordingLookup(),
	})
	if err != nil {
		t.Fatalf("NewRecordingResolver: %v", err)
	}

	identity, err := resolver.Resolve(t.Context(), music.RecordingIdentity{Title: "Bohemian Rhapsody", Artist: "Queen"})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	if got, ok := identity.SourceFor(downloadtest.ProviderYouTube); !ok || got.ExternalID != download.ExternalID(queenVideo) {
		t.Errorf("SourceFor(youtube) = %+v, %v; want %s", got, ok, queenVideo)
	}
}

func TestSilentRecordingSearch_AnswersASongNobodyKnowsLikeTheRealSearch(t *testing.T) {
	for name, recordings := range map[string]download.RecordingSearch{
		"silent":                 downloadtest.SilentRecordingSearch(),
		"find with no track hit": downloadfromsearch.NewSearch(searchtest.NewTracks(t)),
	} {
		t.Run(name, func(t *testing.T) {
			got, err := recordings.SearchRecordings(t.Context(), "Fixture Song Fixture Artist", 5)

			if err != nil || len(got) != 0 {
				t.Errorf("SearchRecordings = %+v, %v, want none and no error", got, err)
			}
		})
	}
}
