package domain_test

import (
	"altune/go-api/internal/library/internal/domain"
	"altune/go-api/internal/library/librarytest"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/errtest"
	"altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/ids/idstest"
	"altune/go-api/internal/shared/music"
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

const maxDurationSeconds = 7 * 24 * 60 * 60

func TestParseAcquisitionStatus(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		input   string
		want    domain.DownloadStatus
		wantErr bool
	}{
		{name: "pending", input: "pending", want: domain.AcquisitionPending},
		{name: "ready", input: "ready", want: domain.AcquisitionReady},
		{name: "failed", input: "failed", want: domain.AcquisitionFailed},
		{name: "invalid value", input: "downloading", wantErr: true},
		{name: "empty string", input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := domain.ParseAcquisitionStatus(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for input %q, got nil", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("ParseAcquisitionStatus(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestAcquisitionStatus_String(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		status domain.DownloadStatus
		want   string
	}{
		{name: "pending", status: domain.AcquisitionPending, want: "pending"},
		{name: "ready", status: domain.AcquisitionReady, want: "ready"},
		{name: "failed", status: domain.AcquisitionFailed, want: "failed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.status.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNewTrack(t *testing.T) {
	t.Parallel()
	userId := ids.NewUserId(ids.Real())

	tests := []struct {
		name      string
		title     string
		artist    string
		album     string
		wantAlbum string
		wantErr   string
	}{
		{
			name:      "valid with all fields",
			title:     "Track Title",
			artist:    "Artist Name",
			album:     "Album Name",
			wantAlbum: "Album Name",
		},
		{
			name:      "empty album falls back to the title (a single)",
			title:     "Track Title",
			artist:    "Artist Name",
			album:     "",
			wantAlbum: "Track Title",
		},
		{
			name:      "blank album falls back to the title",
			title:     "Track Title",
			artist:    "Artist Name",
			album:     "   ",
			wantAlbum: "Track Title",
		},
		{
			name:    "empty title returns error",
			title:   "",
			artist:  "Artist Name",
			album:   "Album Name",
			wantErr: "track title required",
		},
		{
			name:    "empty artist returns error",
			title:   "Track Title",
			artist:  "",
			album:   "Album Name",
			wantErr: "track artist required",
		},
		{
			name:    "whitespace-only title returns error",
			title:   "   ",
			artist:  "Artist Name",
			album:   "Album Name",
			wantErr: "track title required",
		},
		{
			name:    "whitespace-only artist returns error",
			title:   "Track Title",
			artist:  "\t\n ",
			album:   "Album Name",
			wantErr: "track artist required",
		},
		{
			name:    "overlong title returns error",
			title:   strings.Repeat("a", 301),
			artist:  "Artist Name",
			album:   "Album Name",
			wantErr: "track title exceeds 300 characters",
		},
		{
			name:    "overlong artist returns error",
			title:   "Track Title",
			artist:  strings.Repeat("b", 301),
			album:   "Album Name",
			wantErr: "track artist exceeds 300 characters",
		},
		{
			name:    "overlong album returns error",
			title:   "Track Title",
			artist:  "Artist Name",
			album:   strings.Repeat("c", 301),
			wantErr: "track album exceeds 300 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			track, err := domain.NewTrack(domain.NewTrackInput{UserId: userId, Title: tt.title, Artist: tt.artist, Album: tt.album}, clock.Now, ids.Real)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error %q, got nil", tt.wantErr)
				}
				if err.Error() != tt.wantErr {
					t.Errorf("error = %q, want %q", err.Error(), tt.wantErr)
				}
				if track != nil {
					t.Error("expected nil track on error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if track.ID().IsZero() {
				t.Error("expected non-zero ID")
			}
			if track.UserId() != userId {
				t.Errorf("UserId = %v, want %v", track.UserId(), userId)
			}
			if track.Title() != tt.title {
				t.Errorf("Title = %q, want %q", track.Title(), tt.title)
			}
			if track.Artist() != tt.artist {
				t.Errorf("Artist = %q, want %q", track.Artist(), tt.artist)
			}
			if track.Album() != tt.wantAlbum {
				t.Errorf("Album = %q, want %q", track.Album(), tt.wantAlbum)
			}
			if track.DownloadStatus() != domain.AcquisitionPending {
				t.Errorf("AcquisitionStatus = %v, want AcquisitionPending", track.DownloadStatus())
			}
			if track.DedupKey() == "" {
				t.Error("expected non-empty DedupKey")
			}
			if track.DedupKey() != domain.TrackDedupKey(tt.title, tt.artist, tt.wantAlbum) {
				t.Errorf("DedupKey = %q, want %q", track.DedupKey(), domain.TrackDedupKey(tt.title, tt.artist, tt.wantAlbum))
			}
			if track.AddedAt().IsZero() {
				t.Error("expected non-zero AddedAt")
			}
		})
	}
}

func TestNewTrack_AcceptsAlbumAtCap(t *testing.T) {
	t.Parallel()
	album := strings.Repeat("c", 300)

	track, err := domain.NewTrack(domain.NewTrackInput{UserId: ids.NewUserId(ids.Real()), Title: "Track Title", Artist: "Artist Name", Album: album}, clock.Now, ids.Real)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if track.Album() != album {
		t.Errorf("Album length = %d, want 300", len(track.Album()))
	}
}

func TestNewTrack_StoresTrimmedTitleAndArtist(t *testing.T) {
	t.Parallel()
	userId := ids.NewUserId(ids.Real())

	track, err := domain.NewTrack(domain.NewTrackInput{UserId: userId, Title: "  Track Title  ", Artist: "\tArtist Name\n", Album: "Album Name"}, clock.Now, ids.Real)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if track.Title() != "Track Title" {
		t.Errorf("Title = %q, want trimmed %q", track.Title(), "Track Title")
	}
	if track.Artist() != "Artist Name" {
		t.Errorf("Artist = %q, want trimmed %q", track.Artist(), "Artist Name")
	}
	if want := domain.TrackDedupKey("Track Title", "Artist Name", "Album Name"); track.DedupKey() != want {
		t.Errorf("DedupKey = %q, want %q", track.DedupKey(), want)
	}
}

func TestNewTrack_CanonicalizesAlbumAndArtistForGrouping(t *testing.T) {
	t.Parallel()
	userId := ids.NewUserId(ids.Real())

	clean, err := domain.NewTrack(domain.NewTrackInput{UserId: userId, Title: "Halo", Artist: "Beyoncé", Album: "I Am... Sasha Fierce"}, clock.Now, ids.Real)
	if err != nil {
		t.Fatalf("NewTrack(clean): %v", err)
	}
	variant, err := domain.NewTrack(domain.NewTrackInput{UserId: userId, Title: "Other Song", Artist: "  Beyoncé  ", Album: "  I Am...   Sasha Fierce  "}, clock.Now, ids.Real)
	if err != nil {
		t.Fatalf("NewTrack(variant): %v", err)
	}

	if clean.Artist() != variant.Artist() {
		t.Errorf("artist not coalesced: clean %q vs variant %q", clean.Artist(), variant.Artist())
	}
	if clean.Album() != variant.Album() {
		t.Errorf("album not coalesced: clean %q vs variant %q", clean.Album(), variant.Album())
	}
	if clean.Album() != "I Am... Sasha Fierce" {
		t.Errorf("album display mangled: %q", clean.Album())
	}
}

func TestSetAlbumArtist_Canonicalizes(t *testing.T) {
	t.Parallel()
	userId := ids.NewUserId(ids.Real())
	track, err := domain.NewTrack(domain.NewTrackInput{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"}, clock.Now, ids.Real)
	if err != nil {
		t.Fatalf("NewTrack: %v", err)
	}

	track.SetAlbumArtist("  Various   Artists  ")
	if track.AlbumArtist() == nil || *track.AlbumArtist() != "Various Artists" {
		t.Errorf("SetAlbumArtist = %v, want canonical %q", track.AlbumArtist(), "Various Artists")
	}

	track.SetAlbumArtist("   ")
	if track.AlbumArtist() != nil {
		t.Errorf("blank album_artist should clear the field, got %v", track.AlbumArtist())
	}
}

func TestTrack_MarkReady(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		audioRef string
		wantErr  string
	}{
		{
			name:     "valid audioRef sets status and AudioRef",
			audioRef: "s3://bucket/track.opus",
		},
		{
			name:     "empty audioRef returns error",
			audioRef: "",
			wantErr:  "audio_ref required for ready status",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			track := newTestTrack(t)
			reason := "old failure"
			librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) { s.FailureReason = &reason })

			err := track.MarkReady(tt.audioRef, ids.Real)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error %q, got nil", tt.wantErr)
				}
				if err.Error() != tt.wantErr {
					t.Errorf("error = %q, want %q", err.Error(), tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if track.DownloadStatus() != domain.AcquisitionReady {
				t.Errorf("AcquisitionStatus = %v, want AcquisitionReady", track.DownloadStatus())
			}
			if track.AudioRef() == nil || *track.AudioRef() != tt.audioRef {
				t.Errorf("AudioRef = %v, want %q", track.AudioRef(), tt.audioRef)
			}
			if track.FailureReason() != nil {
				t.Errorf("FailureReason should be nil after MarkReady, got %q", *track.FailureReason())
			}
			if track.AudioVersion() == "" {
				t.Error("a ready track must carry a non-empty audio version")
			}
		})
	}
}

func TestTrack_AudioVersion(t *testing.T) {
	t.Parallel()

	t.Run("is empty until audio has been written", func(t *testing.T) {
		t.Parallel()
		track := newTestTrack(t)

		if track.AudioVersion() != "" {
			t.Errorf("AudioVersion = %q, want empty for a track with no audio", track.AudioVersion())
		}
	})

	t.Run("changes on every re-acquisition, even when the audio ref is byte-identical", func(t *testing.T) {
		t.Parallel()
		track := newTestTrack(t)
		const sameRef = "s3://bucket/track.opus"

		seen := make(map[string]bool)
		for i := 0; i < 100; i++ {
			if err := track.MarkReady(sameRef, ids.Real); err != nil {
				t.Fatalf("acquisition %d: %v", i, err)
			}
			if seen[track.AudioVersion()] {
				t.Fatalf("AudioVersion %q repeated on acquisition %d — a client keyed on it would keep the old audio", track.AudioVersion(), i)
			}
			seen[track.AudioVersion()] = true
		}
	})

	t.Run("survives a round trip through MarkFailed and back", func(t *testing.T) {
		t.Parallel()
		track := newTestTrack(t)

		if err := track.MarkReady("s3://bucket/track.opus", ids.Real); err != nil {
			t.Fatalf("first acquisition: %v", err)
		}
		first := track.AudioVersion()

		if err := track.MarkFailed("download_failed"); err != nil {
			t.Fatalf("mark failed: %v", err)
		}
		if err := track.MarkReady("s3://bucket/track.opus", ids.Real); err != nil {
			t.Fatalf("retry: %v", err)
		}

		if track.AudioVersion() == first {
			t.Error("a retry after a failure must still publish a fresh version")
		}
	})
}

func TestTrack_MarkFailed(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		reason  string
		wantErr string
	}{
		{
			name:   "valid reason sets status and FailureReason",
			reason: "download timeout",
		},
		{
			name:    "empty reason returns error",
			reason:  "",
			wantErr: "failure_reason required for failed status",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			track := newTestTrack(t)
			ref := "s3://bucket/track.opus"
			librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) { s.AudioRef = &ref })

			err := track.MarkFailed(tt.reason)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error %q, got nil", tt.wantErr)
				}
				if err.Error() != tt.wantErr {
					t.Errorf("error = %q, want %q", err.Error(), tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if track.DownloadStatus() != domain.AcquisitionFailed {
				t.Errorf("AcquisitionStatus = %v, want AcquisitionFailed", track.DownloadStatus())
			}
			if track.FailureReason() == nil || *track.FailureReason() != tt.reason {
				t.Errorf("FailureReason = %v, want %q", track.FailureReason(), tt.reason)
			}
			if track.AudioRef() != nil {
				t.Errorf("AudioRef should be nil after MarkFailed, got %q", *track.AudioRef())
			}
		})
	}
}

func TestTrack_RevertToPending(t *testing.T) {
	t.Parallel()
	track := newTestTrack(t)

	if err := track.MarkReady("s3://bucket/track.opus", ids.Real); err != nil {
		t.Fatalf("setup: MarkReady failed: %v", err)
	}

	if err := track.RevertToPending(clock.Now); err != nil {
		t.Fatalf("RevertToPending: %v", err)
	}

	if track.DownloadStatus() != domain.AcquisitionPending {
		t.Errorf("AcquisitionStatus = %v, want AcquisitionPending", track.DownloadStatus())
	}
	if track.AudioRef() != nil {
		t.Errorf("AudioRef should be nil after RevertToPending, got %q", *track.AudioRef())
	}
	if track.FailureReason() != nil {
		t.Errorf("FailureReason should be nil after RevertToPending, got %q", *track.FailureReason())
	}
}

func TestTrack_SetAcquisitionConfidence(t *testing.T) {
	tests := []struct {
		name       string
		confidence float64
		evidence   string
		wantErr    bool
	}{
		{"zero", 0, `{"verdict":"hard"}`, false},
		{"one", 1, `{"verdict":"hard"}`, false},
		{"middle without evidence", 0.5, "", false},
		{"above one", 1.01, `{}`, true},
		{"below zero", -0.01, `{}`, true},
		{"NaN", math.NaN(), `{}`, true},
		{"malformed evidence", 0.5, `{"verdict":`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			track, err := domain.NewTrack(domain.NewTrackInput{UserId: ids.NewUserId(ids.Real()), Title: "Song", Artist: "Artist", Album: "Album"}, clock.Now, ids.Real)
			if err != nil {
				t.Fatalf("NewTrack: %v", err)
			}
			err = track.SetAcquisitionConfidence(tt.confidence, json.RawMessage(tt.evidence))
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				if track.ConfidenceScore() != nil || track.EvidenceJSON() != nil {
					t.Errorf("rejected call mutated the track: %v %s", track.ConfidenceScore(), track.EvidenceJSON())
				}
				return
			}
			if got := track.AcquisitionConfidence(); got != tt.confidence {
				t.Errorf("AcquisitionConfidence() = %v, want %v", got, tt.confidence)
			}
			if got := string(track.AcquisitionEvidence()); got != tt.evidence {
				t.Errorf("AcquisitionEvidence() = %q, want %q", got, tt.evidence)
			}
		})
	}
}

func TestTrack_IsStreamable(t *testing.T) {
	t.Parallel()
	audioRef := "s3://bucket/track.opus"

	tests := []struct {
		name  string
		setup func(*domain.Track)
		want  bool
	}{
		{
			name: "ready with audioRef is streamable",
			setup: func(tr *domain.Track) {
				librarytest.AmendTrack(tr, func(s *librarytest.TrackSnapshot) {
					s.DownloadStatus = domain.AcquisitionReady
					s.AudioRef = &audioRef
				})
			},
			want: true,
		},
		{
			name: "ready without audioRef is not streamable",
			setup: func(tr *domain.Track) {
				librarytest.AmendTrack(tr, func(s *librarytest.TrackSnapshot) {
					s.DownloadStatus = domain.AcquisitionReady
					s.AudioRef = nil
				})
			},
			want: false,
		},
		{
			name: "pending is not streamable",
			setup: func(tr *domain.Track) {
				librarytest.AmendTrack(tr, func(s *librarytest.TrackSnapshot) { s.DownloadStatus = domain.AcquisitionPending })
			},
			want: false,
		},
		{
			name: "failed is not streamable",
			setup: func(tr *domain.Track) {
				librarytest.AmendTrack(tr, func(s *librarytest.TrackSnapshot) { s.DownloadStatus = domain.AcquisitionFailed })
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			track := newTestTrack(t)
			tt.setup(track)
			if got := track.IsStreamable(); got != tt.want {
				t.Errorf("IsStreamable() = %v, want %v", got, tt.want)
			}
		})
	}
}

func newTestTrack(t *testing.T) *domain.Track {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	track, err := domain.NewTrack(domain.NewTrackInput{UserId: userId, Title: "Test Title", Artist: "Test Artist", Album: "Test Album"}, clock.Now, ids.Real)
	if err != nil {
		t.Fatalf("newTestTrack: unexpected error: %v", err)
	}
	return track
}

func TestSetAlbum_KeepsTheDedupKeyInStep(t *testing.T) {
	t.Parallel()
	userId := ids.NewUserId(ids.Real())
	track, err := domain.NewTrack(domain.NewTrackInput{UserId: userId, Title: "Crook", Artist: "Raf Saperra", Album: "Some Album"}, clock.Now, ids.Real)
	if err != nil {
		t.Fatalf("new track: %v", err)
	}

	track.SetAlbum("Other Album")

	if track.Album() != "Other Album" {
		t.Errorf("Album = %q, want %q", track.Album(), "Other Album")
	}
	if want := domain.TrackDedupKey("Crook", "Raf Saperra", "Other Album"); track.DedupKey() != want {
		t.Errorf("DedupKey = %q, want %q", track.DedupKey(), want)
	}
}

func TestSetAlbum_BlankFallsBackToTheTitle(t *testing.T) {
	t.Parallel()
	track := librarytest.RestoreTrack(librarytest.TrackSnapshot{Title: "Crook", Artist: "Raf Saperra", Album: ""})

	track.SetAlbum("")

	if track.Album() != "Crook" {
		t.Errorf("Album = %q, want the title", track.Album())
	}
	if want := domain.TrackDedupKey("Crook", "Raf Saperra", "Crook"); track.DedupKey() != want {
		t.Errorf("DedupKey = %q, want %q", track.DedupKey(), want)
	}
}

func newTrackWith(mutate func(*domain.NewTrackInput)) (*domain.Track, error) {
	in := domain.NewTrackInput{UserId: ids.NewUserId(ids.Real()), Title: "Title", Artist: "Artist", Album: "Album"}
	mutate(&in)
	track, err := domain.NewTrack(in, clock.Now, ids.Real)
	return track, errtest.Surface(err)
}

func TestNewTrack_RefusesWhatTheAddPathUsedToCheckInTheService(t *testing.T) {
	t.Parallel()

	tooMany := make([]domain.FeaturedArtist, domain.MaxFeaturedArtistsPerTrack+1)
	for i := range tooMany {
		tooMany[i] = domain.FeaturedArtist{Name: "Guest"}
	}
	emptyKey := ""
	longKey := strings.Repeat("k", domain.MaxIdempotencyKeyLength+1)
	overlong := strings.Repeat("x", 301)
	nul := "a\x00b"
	tests := []struct {
		name   string
		mutate func(*domain.NewTrackInput)
	}{
		{"too many featured artists", func(in *domain.NewTrackInput) { in.FeaturedArtists = tooMany }},
		{"featured artist with a NUL byte", func(in *domain.NewTrackInput) {
			in.FeaturedArtists = []domain.FeaturedArtist{{Name: nul}}
		}},
		{"empty idempotency key", func(in *domain.NewTrackInput) { in.IdempotencyKey = &emptyKey }},
		{"overlong idempotency key", func(in *domain.NewTrackInput) { in.IdempotencyKey = &longKey }},
		{"overlong artwork url", func(in *domain.NewTrackInput) { in.ArtworkURL = &overlong }},
		{"NUL byte in isrc", func(in *domain.NewTrackInput) { in.ISRC = &nul }},
		{"overlong album artist", func(in *domain.NewTrackInput) { in.AlbumArtist = &overlong }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			track, err := newTrackWith(tt.mutate)

			var validation *domain.ValidationError
			if !errors.As(err, &validation) || track != nil {
				t.Fatalf("NewTrack = %v, %v, want a validation error and no track", track, err)
			}
		})
	}
}

func TestNewTrack_KeepsAnAlbumArtistInCanonicalForm(t *testing.T) {
	t.Parallel()
	artist := "  Various   Artists "

	track, err := newTrackWith(func(in *domain.NewTrackInput) { in.AlbumArtist = &artist })
	if err != nil {
		t.Fatalf("NewTrack: %v", err)
	}
	if got := track.AlbumArtist(); got == nil || *got != "Various Artists" {
		t.Fatalf("AlbumArtist = %v, want Various Artists", got)
	}
}

func TestTrackTextLengthMessages(t *testing.T) {
	t.Parallel()
	overlong := strings.Repeat("x", 301)
	newTrackErr := func(in domain.NewTrackInput) error {
		in.UserId, in.Title, in.Artist, in.Album = ids.NewUserId(ids.Real()), "Title", "Artist", "Album"
		_, err := domain.NewTrack(in, clock.Now, ids.Real)
		return errtest.Surface(err)
	}
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"optional album artist", newTrackErr(domain.NewTrackInput{AlbumArtist: &overlong}), "validate optional track text: track album_artist exceeds 300 characters"},
		{"optional genre", newTrackErr(domain.NewTrackInput{Genre: &overlong}), "validate optional track text: track genre exceeds 300 characters"},
		{"source url", domain.ValidateSourceURL("https://example.com/" + overlong), "track source_url exceeds 300 characters"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.err == nil || tt.err.Error() != tt.want {
				t.Fatalf("error = %v, want %q", tt.err, tt.want)
			}
		})
	}
}

func TestNulByteRefusedByEveryTextEntryPoint(t *testing.T) {
	t.Parallel()
	userId := ids.NewUserId(ids.Real())
	newTrackErr := func(title, artist, album string) error {
		_, err := domain.NewTrack(domain.NewTrackInput{UserId: userId, Title: title, Artist: artist, Album: album}, clock.Now, ids.Real)
		return errtest.Surface(err)
	}
	tests := []struct {
		name     string
		validate func(text string) error
		want     string
	}{
		{
			"track title",
			func(s string) error { return newTrackErr(s, "Artist", "Album") },
			"track title must not contain a NUL byte",
		},
		{
			"track artist",
			func(s string) error { return newTrackErr("Title", s, "Album") },
			"track artist must not contain a NUL byte",
		},
		{
			"track album",
			func(s string) error { return newTrackErr("Title", "Artist", s) },
			"track album must not contain a NUL byte",
		},
		{
			"optional track text",
			func(s string) error {
				_, err := domain.NewTrack(domain.NewTrackInput{UserId: userId, Title: "Title", Artist: "Artist", Album: "Album", Genre: &s}, clock.Now, ids.Real)
				return errtest.Surface(err)
			},
			"validate optional track text: track genre must not contain a NUL byte",
		},
		{
			"playlist name",
			func(s string) error {
				_, err := domain.NewPlaylist(userId, s, time.Unix(0, 0), ids.Real)
				return errtest.Surface(err)
			},
			"playlist name must not contain a NUL byte",
		},
		{
			"featured artist name",
			func(s string) error { return domain.ValidateFeaturedArtist(domain.FeaturedArtist{Name: s}) },
			"track featured_artists name must not contain a NUL byte",
		},
		{
			"featured artist mbid",
			func(s string) error {
				return domain.ValidateFeaturedArtist(domain.FeaturedArtist{MBID: domain.MBID(s)})
			},
			"track featured_artists mbid must not contain a NUL byte",
		},
		{
			"source url",
			func(s string) error { return domain.ValidateSourceURL("https://example.com/" + s) },
			"track source_url is malformed",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.validate("a\x00b")
			if err == nil || err.Error() != tt.want {
				t.Fatalf("error for NUL input = %v, want %q", err, tt.want)
			}
			librarytest.AssertValidationError(t, err)
			if err := tt.validate("ab"); err != nil {
				t.Errorf("same text without the NUL was rejected: %v", err)
			}
		})
	}
}

func markerUserId(t *testing.T) ids.UserId {
	t.Helper()
	return ids.NewUserId(ids.Real())
}

func TestNewTrack_SetsInFlightMarker(t *testing.T) {
	t.Parallel()
	track, err := domain.NewTrack(domain.NewTrackInput{UserId: markerUserId(t), Title: "Title", Artist: "Artist", Album: "Album"}, clock.Now, ids.Real)
	if err != nil {
		t.Fatalf("NewTrack: %v", err)
	}
	if track.DownloadStatus() != domain.AcquisitionPending {
		t.Fatalf("status = %v, want pending", track.DownloadStatus())
	}
	if track.AcquisitionStartedAt() == nil {
		t.Fatal("AcquisitionStartedAt = nil, want the in-flight marker set at creation")
	}
	if !track.AcquisitionStartedAt().Equal(track.AddedAt()) {
		t.Errorf("AcquisitionStartedAt = %v, want it to equal AddedAt %v", track.AcquisitionStartedAt(), track.AddedAt())
	}
}

func TestTrack_MarkReady_ClearsInFlightMarker(t *testing.T) {
	t.Parallel()
	track, err := domain.NewTrack(domain.NewTrackInput{UserId: markerUserId(t), Title: "Title", Artist: "Artist", Album: "Album"}, clock.Now, ids.Real)
	if err != nil {
		t.Fatalf("NewTrack: %v", err)
	}
	if err := track.MarkReady("s3://bucket/audio.opus", ids.Real); err != nil {
		t.Fatalf("MarkReady: %v", err)
	}
	if track.AcquisitionStartedAt() != nil {
		t.Errorf("AcquisitionStartedAt = %v, want nil after MarkReady", track.AcquisitionStartedAt())
	}
}

func TestTrack_MarkFailed_ClearsInFlightMarker(t *testing.T) {
	t.Parallel()
	track, err := domain.NewTrack(domain.NewTrackInput{UserId: markerUserId(t), Title: "Title", Artist: "Artist", Album: "Album"}, clock.Now, ids.Real)
	if err != nil {
		t.Fatalf("NewTrack: %v", err)
	}
	if err := track.MarkFailed(string(domain.FailureAcquisitionInterrupted)); err != nil {
		t.Fatalf("MarkFailed: %v", err)
	}
	if track.AcquisitionStartedAt() != nil {
		t.Errorf("AcquisitionStartedAt = %v, want nil after MarkFailed", track.AcquisitionStartedAt())
	}
}

func TestTrack_RevertToPending_RefreshesInFlightMarker(t *testing.T) {
	t.Parallel()
	track, err := domain.NewTrack(domain.NewTrackInput{UserId: markerUserId(t), Title: "Title", Artist: "Artist", Album: "Album"}, clock.Now, ids.Real)
	if err != nil {
		t.Fatalf("NewTrack: %v", err)
	}
	if err := track.MarkFailed("download_failed"); err != nil {
		t.Fatalf("MarkFailed: %v", err)
	}

	if err := track.RevertToPending(clock.Now); err != nil {
		t.Fatalf("RevertToPending: %v", err)
	}

	if track.DownloadStatus() != domain.AcquisitionPending {
		t.Fatalf("status = %v, want pending", track.DownloadStatus())
	}
	if track.AcquisitionStartedAt() == nil {
		t.Fatal("AcquisitionStartedAt = nil, want a fresh marker after RevertToPending")
	}
}

func TestFailureMessage_AcquisitionInterrupted(t *testing.T) {
	t.Parallel()
	reason := string(domain.FailureAcquisitionInterrupted)
	if got := domain.FailureMessage(&reason); got != "Acquisition was interrupted" {
		t.Errorf("FailureMessage = %q, want %q", got, "Acquisition was interrupted")
	}
}

func TestAcquisitionFailureCodes_KeepTheirStoredValues(t *testing.T) {
	t.Parallel()
	stored := []struct {
		code domain.FailureCode
		want string
	}{
		{domain.FailureAcquisitionInterrupted, "acquisition_interrupted"},
		{domain.FailureAcquisitionRefused, "acquisition_refused"},
	}
	for _, s := range stored {
		if string(s.code) != s.want {
			t.Errorf("stored failure code = %q, want %q", s.code, s.want)
		}
	}
}

func TestOptionalTrackLength_RejectsUnstorableValues(t *testing.T) {
	t.Parallel()
	for name, seconds := range map[string]float64{
		"+Inf":      math.Inf(1),
		"-Inf":      math.Inf(-1),
		"NaN":       math.NaN(),
		"negative":  -1,
		"above cap": maxDurationSeconds + 1,
		"max float": math.MaxFloat64,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			length, err := domain.OptionalTrackLength(&seconds)

			librarytest.AssertValidationError(t, err)
			if length.Known() {
				t.Errorf("length = %v, want unknown", length.Seconds())
			}
		})
	}
}

func TestOptionalTrackLength_ParsesAbsentAndZeroAsUnknown(t *testing.T) {
	t.Parallel()
	zero := 0.0
	for name, in := range map[string]*float64{"absent": nil, "zero": &zero} {
		length, err := domain.OptionalTrackLength(in)
		if err != nil || length.Known() {
			t.Errorf("%s: OptionalTrackLength = %v, %v; want nil error and unknown", name, length, err)
		}
	}
}

func TestTrackSetDuration_StoresKnownAndIgnoresUnknown(t *testing.T) {
	t.Parallel()
	track := &domain.Track{}

	track.SetDuration(music.TrackLength{})
	if track.Duration().Known() {
		t.Fatalf("SetDuration(unknown) stored %v, want unset", track.Duration().Seconds())
	}
	track.SetDuration(audioLength(t, maxDurationSeconds))
	if track.Duration().Seconds() != maxDurationSeconds {
		t.Errorf("Duration = %v, want %d", track.Duration().Seconds(), maxDurationSeconds)
	}
	track.SetDuration(music.TrackLength{})
	if track.Duration().Seconds() != maxDurationSeconds {
		t.Errorf("Duration = %v after setting unknown, want it kept", track.Duration().Seconds())
	}
}

func TestTotalDurationSeconds_FiniteAtCap(t *testing.T) {
	t.Parallel()
	tracks := make([]*domain.Track, 10000)
	for i := range tracks {
		tracks[i] = &domain.Track{}
		tracks[i].SetDuration(audioLength(t, maxDurationSeconds))
	}

	if total := domain.TotalDurationSeconds(tracks); math.IsInf(total, 0) || math.IsNaN(total) {
		t.Errorf("TotalDurationSeconds = %v, want finite", total)
	}
}

const transitionRef = "s3://bucket/track.opus"

type trackState func(t *testing.T) *domain.Track

func pendingTrack(t *testing.T) *domain.Track {
	t.Helper()
	return newTestTrack(t)
}

func readyTrack(t *testing.T) *domain.Track {
	t.Helper()
	track := newTestTrack(t)
	if err := track.MarkReady(transitionRef, ids.Real); err != nil {
		t.Fatalf("setup MarkReady: %v", err)
	}
	return track
}

func failedTrack(t *testing.T) *domain.Track {
	t.Helper()
	track := newTestTrack(t)
	if err := track.MarkFailed("download_failed"); err != nil {
		t.Fatalf("setup MarkFailed: %v", err)
	}
	return track
}

func readyWithoutAudioTrack(t *testing.T) *domain.Track {
	t.Helper()
	track := newTestTrack(t)
	return librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) {
		s.DownloadStatus = domain.AcquisitionReady
		s.AcquisitionStartedAt = nil
	})
}

var transitions = map[string]func(*domain.Track) error{
	"MarkReady":        func(tr *domain.Track) error { return tr.MarkReady("s3://bucket/other.opus", ids.Real) },
	"MarkReadySameRef": func(tr *domain.Track) error { return tr.MarkReady(transitionRef, ids.Real) },
	"ReplaceAudio":     func(tr *domain.Track) error { return tr.ReplaceAudio("s3://bucket/other.opus", ids.Real) },
	"MarkFailed":       func(tr *domain.Track) error { return tr.MarkFailed("audio file missing from storage") },
	"FailAcquisition":  func(tr *domain.Track) error { return tr.FailAcquisition("no_match_found") },
	"RevertToPending":  func(tr *domain.Track) error { return tr.RevertToPending(clock.Now) },
}

func TestTrack_IllegalAcquisitionTransitionsAreRefusedAndLeaveTheTrackUnchanged(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		from   trackState
		method string
	}{
		{"MarkReady on a ready track under a different ref", readyTrack, "MarkReady"},
		{"ReplaceAudio on a pending track", pendingTrack, "ReplaceAudio"},
		{"ReplaceAudio on a failed track", failedTrack, "ReplaceAudio"},
		{"MarkFailed on a failed track (duplicate failure)", failedTrack, "MarkFailed"},
		{"FailAcquisition on a ready track (stale failure after success)", readyTrack, "FailAcquisition"},
		{"FailAcquisition on a failed track", failedTrack, "FailAcquisition"},
		{"RevertToPending on a pending track", pendingTrack, "RevertToPending"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			track := tc.from(t)
			before := *track

			err := transitions[tc.method](track)

			if !errors.Is(err, domain.ErrIllegalAcquisitionTransition) {
				t.Fatalf("%s error = %v, want ErrIllegalAcquisitionTransition", tc.method, err)
			}
			if !reflect.DeepEqual(*track, before) {
				t.Errorf("track changed by a refused transition:\n got %+v\nwant %+v", *track, before)
			}
		})
	}
}

func TestTrack_LegalAcquisitionTransitionsSucceed(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		from   trackState
		method string
		want   domain.DownloadStatus
	}{
		{"MarkReady from pending (acquisition completed)", pendingTrack, "MarkReady", domain.AcquisitionReady},
		{"MarkReady from failed (late success, backfill)", failedTrack, "MarkReady", domain.AcquisitionReady},
		{"MarkReady on ready without audio (backfill repair)", readyWithoutAudioTrack, "MarkReady", domain.AcquisitionReady},
		{"MarkReady on ready under the same ref (duplicate completion rewrote it)", readyTrack, "MarkReadySameRef", domain.AcquisitionReady},
		{"ReplaceAudio on a ready track", readyTrack, "ReplaceAudio", domain.AcquisitionReady},
		{"MarkFailed from pending (refused schedule, stale sweep)", pendingTrack, "MarkFailed", domain.AcquisitionFailed},
		{"MarkFailed from ready (audio missing from storage)", readyTrack, "MarkFailed", domain.AcquisitionFailed},
		{"FailAcquisition from pending", pendingTrack, "FailAcquisition", domain.AcquisitionFailed},
		{"RevertToPending from ready (re-acquire)", readyTrack, "RevertToPending", domain.AcquisitionPending},
		{"RevertToPending from failed (retry)", failedTrack, "RevertToPending", domain.AcquisitionPending},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			track := tc.from(t)

			if err := transitions[tc.method](track); err != nil {
				t.Fatalf("%s: %v", tc.method, err)
			}
			if track.DownloadStatus() != tc.want {
				t.Errorf("status = %v, want %v", track.DownloadStatus(), tc.want)
			}
		})
	}
}

func TestSetDownloadProvenance_RejectsUnknownValues(t *testing.T) {
	track := &domain.Track{}

	track.SetDownloadProvenance("nonsense")
	if track.DownloadProvenance() != nil {
		t.Errorf("an unknown provenance must not be written, got %q", *track.DownloadProvenance())
	}

	track.SetDownloadProvenance(domain.ProvenanceVerified)
	if track.DownloadProvenance() == nil || *track.DownloadProvenance() != "verified" {
		t.Errorf("provenance = %v, want verified", track.DownloadProvenance())
	}
}

const reRecordingMBID = "25d68187-ee71-4f06-9e58-0b49d66bf8a8"

func studioLabelledTrack(t *testing.T) *domain.Track {
	t.Helper()
	track, err := domain.NewTrack(domain.NewTrackInput{UserId: ids.NewUserId(ids.Real()), Title: "It's Only Love", Artist: "Bryan Adams", Album: "Reckless"}, clock.Now, ids.Real)
	if err != nil {
		t.Fatal(err)
	}
	studioMBID, studioISRC, studioYear := domain.MBID("7933a65c-2c66-4ec1-9880-e46b5d2f05de"), "USAM18490008", 1984
	return librarytest.AmendTrack(track, func(s *librarytest.TrackSnapshot) {
		s.CatalogMBID, s.ISRC, s.Year, s.CatalogDuration = &studioMBID, &studioISRC, &studioYear, audioLength(t, 195)
	})
}

func TestTrack_RelabelAsRecordingNamesTheStoredRecording(t *testing.T) {
	t.Parallel()
	track := studioLabelledTrack(t)
	if track.Relabelled() {
		t.Fatal("Relabelled() = true before any relabel")
	}

	err := track.RelabelAsRecording(reRecordingMBID, "It’s Only Love (classic version)", "It’s Only Love", 2025, "IETLH2500023", music.KnownTrackLength(194), clock.Now)
	if err != nil {
		t.Fatal(err)
	}

	if track.Title() != "It’s Only Love (classic version)" || track.Album() != "It’s Only Love" {
		t.Errorf("title/album = %q / %q", track.Title(), track.Album())
	}
	if track.Year() == nil || *track.Year() != 2025 {
		t.Errorf("Year = %v, want 2025", track.Year())
	}
	if track.ISRC() == nil || *track.ISRC() != "IETLH2500023" {
		t.Errorf("ISRC = %v, want IETLH2500023", track.ISRC())
	}
	if track.CatalogMBID() == nil || *track.CatalogMBID() != reRecordingMBID {
		t.Errorf("CatalogMBID = %v, want %s", track.CatalogMBID(), reRecordingMBID)
	}
	if track.CatalogDuration().Seconds() != 194 {
		t.Errorf("CatalogDuration = %v, want 194", track.CatalogDuration().Seconds())
	}
	if want := domain.TrackDedupKey(track.Title(), "Bryan Adams", track.Album()); track.DedupKey() != want {
		t.Errorf("DedupKey = %q, want %q", track.DedupKey(), want)
	}
	if !track.Relabelled() {
		t.Error("Relabelled() = false after a relabel")
	}
}

func TestTrack_RelabelAsRecordingClearsWhatTheRecordingDoesNotKnow(t *testing.T) {
	t.Parallel()
	track := studioLabelledTrack(t)

	if err := track.RelabelAsRecording(reRecordingMBID, "Live Cut", "", 0, "", music.TrackLength{}, clock.Now); err != nil {
		t.Fatal(err)
	}

	if track.Album() != "Live Cut" {
		t.Errorf("Album = %q, want the title", track.Album())
	}
	if track.Year() != nil || track.ISRC() != nil || track.CatalogDuration().Known() {
		t.Errorf("year/isrc/length = %v/%v/%v, want all cleared", track.Year(), track.ISRC(), track.CatalogDuration().Seconds())
	}
}

func TestTrack_RelabelAsRecordingRefusesAndChangesNothing(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, mbid, title string
	}{
		{name: "empty mbid", mbid: "", title: "Title"},
		{name: "malformed mbid", mbid: "nope", title: "Title"},
		{name: "empty title", mbid: reRecordingMBID, title: ""},
		{name: "title with NUL", mbid: reRecordingMBID, title: "a\x00b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			track := studioLabelledTrack(t)
			before := *track

			if err := track.RelabelAsRecording(domain.MBID(tt.mbid), tt.title, "Album", 2025, "IETLH2500023", music.KnownTrackLength(194), clock.Now); err == nil {
				t.Fatal("expected an error")
			}

			if !reflect.DeepEqual(*track, before) {
				t.Errorf("track changed on a refused relabel: %+v", *track)
			}
			if track.Relabelled() {
				t.Error("Relabelled() = true after a refused relabel")
			}
		})
	}
}

func TestTrack_ARelabelledTrackKeepsItsArtistAndDedupsLikeOneAddedUnderTheNewLabels(t *testing.T) {
	t.Parallel()
	track := studioLabelledTrack(t)
	studioKey := track.DedupKey()

	if err := track.RelabelAsRecording(reRecordingMBID, "It’s Only Love (classic version)", "It’s Only Love", 2025, "IETLH2500023", music.KnownTrackLength(194), clock.Now); err != nil {
		t.Fatal(err)
	}

	if track.Artist() != "Bryan Adams" {
		t.Errorf("Artist = %q, want the artist kept", track.Artist())
	}
	if track.DedupKey() == studioKey {
		t.Error("DedupKey still names the studio recording after a relabel")
	}
	addedFresh, err := domain.NewTrack(domain.NewTrackInput{UserId: track.UserId(), Title: "It’s Only Love (classic version)", Artist: "Bryan Adams", Album: "It’s Only Love"}, clock.Now, ids.Real)
	if err != nil {
		t.Fatal(err)
	}
	if track.DedupKey() != addedFresh.DedupKey() {
		t.Errorf("DedupKey = %q, want %q (the key a track added under the new labels gets)", track.DedupKey(), addedFresh.DedupKey())
	}
}

func TestTrack_RelabelAsRecordingRefusesBadAlbumTextAndChangesNothing(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, album, isrc string }{
		{name: "album with NUL", album: "a\x00b", isrc: "IETLH2500023"},
		{name: "album past the text limit", album: strings.Repeat("a", domain.MaxLibrarySearchLength+1), isrc: "IETLH2500023"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			track := studioLabelledTrack(t)
			before := *track

			if err := track.RelabelAsRecording(reRecordingMBID, "Title", tt.album, 2025, tt.isrc, music.KnownTrackLength(194), clock.Now); err == nil {
				t.Fatal("expected an error")
			}
			if !reflect.DeepEqual(*track, before) {
				t.Errorf("track changed on a refused relabel: %+v", *track)
			}
			if track.Relabelled() {
				t.Error("Relabelled() = true after a refused relabel")
			}
		})
	}
}

func TestTrack_RelabelAsRecordingAcceptsAnAlbumAtTheTextLimit(t *testing.T) {
	t.Parallel()
	track := studioLabelledTrack(t)
	album := strings.Repeat("a", domain.MaxLibrarySearchLength)

	if err := track.RelabelAsRecording(reRecordingMBID, "Title", album, 2025, "IETLH2500023", music.KnownTrackLength(194), clock.Now); err != nil {
		t.Fatalf("album at the limit refused: %v", err)
	}
	if track.Album() != album {
		t.Error("album at the limit not stored")
	}
}

func audioLength(t *testing.T, seconds float64) music.TrackLength {
	t.Helper()
	length, err := music.TrackLengthOf(seconds)
	if err != nil {
		t.Fatal(err)
	}
	return length
}

func TestTrack_RecordAudioLengthFlagsAudioThatIsNotTheCatalogRecording(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		catalog  float64
		audio    float64
		wantFlag bool
	}{
		{"five seconds off a short track", 100, 105, false},
		{"just past five seconds off a short track", 100, 105.1, true},
		{"three percent off a long track", 400, 388, false},
		{"just past three percent off a long track", 400, 387.9, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			track := librarytest.RestoreTrack(librarytest.TrackSnapshot{AudioLengthMismatch: !tt.wantFlag})
			track.SetCatalogDuration(audioLength(t, tt.catalog))

			if !track.RecordAudioLength(audioLength(t, tt.audio)) {
				t.Fatalf("RecordAudioLength(%v s) = false, want the audio checked against the %v s catalog length", tt.audio, tt.catalog)
			}
			if track.AudioLengthMismatch() != tt.wantFlag {
				t.Errorf("AudioLengthMismatch = %v, want %v", track.AudioLengthMismatch(), tt.wantFlag)
			}
		})
	}
}

func TestTrack_RecordAudioLengthLeavesTheFlagWhileEitherLengthIsUnknown(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		catalog music.TrackLength
		audio   float64
	}{
		{"no catalog length", music.TrackLength{}, 200},
		{"no measured length", music.KnownTrackLength(200), 0},
	}
	for _, tt := range tests {
		for name, flagged := range map[string]bool{"flagged": true, "unflagged": false} {
			t.Run(tt.name+", "+name, func(t *testing.T) {
				t.Parallel()
				track := librarytest.RestoreTrack(librarytest.TrackSnapshot{CatalogDuration: tt.catalog, AudioLengthMismatch: flagged})

				if track.RecordAudioLength(audioLength(t, tt.audio)) {
					t.Error("RecordAudioLength = true, want nothing compared while a length is unknown")
				}
				if track.AudioLengthMismatch() != flagged {
					t.Errorf("AudioLengthMismatch = %v, want it left at %v", track.AudioLengthMismatch(), flagged)
				}
			})
		}
	}
}

func TestNewTrack_RefusesANilClock(t *testing.T) {
	track, err := domain.NewTrack(domain.NewTrackInput{UserId: ids.NewUserId(ids.Real()), Title: "Title", Artist: "Artist", Album: "Album"}, nil, ids.Real)

	if !errors.Is(err, domain.ErrTrackTimestampClockRequired) || track != nil {
		t.Fatalf("NewTrack(nil clock) = (%v, %v), want ErrTrackTimestampClockRequired and no track", track, err)
	}
}

func TestNewTrack_RefusesANilIDSource(t *testing.T) {
	track, err := domain.NewTrack(domain.NewTrackInput{UserId: ids.NewUserId(ids.Real()), Title: "Title", Artist: "Artist", Album: "Album"}, clock.Now, nil)

	if !errors.Is(err, domain.ErrIDSourceRequired) || track != nil {
		t.Fatalf("NewTrack(nil id source) = (%v, %v), want ErrIDSourceRequired and no track", track, err)
	}
}

func TestMarkReadyAndReplaceAudio_RefuseANilIDSource(t *testing.T) {
	track, err := domain.NewTrack(domain.NewTrackInput{UserId: ids.NewUserId(ids.Real()), Title: "Title", Artist: "Artist", Album: "Album"}, clock.Now, ids.Real)
	if err != nil {
		t.Fatalf("NewTrack: %v", err)
	}

	if err := track.MarkReady("s3://bucket/a.opus", nil); !errors.Is(err, domain.ErrIDSourceRequired) {
		t.Errorf("MarkReady(nil id source) = %v, want ErrIDSourceRequired", err)
	}
	if err := track.MarkReady("s3://bucket/a.opus", ids.Real); err != nil {
		t.Fatalf("MarkReady: %v", err)
	}
	if err := track.ReplaceAudio("s3://bucket/b.opus", nil); !errors.Is(err, domain.ErrIDSourceRequired) {
		t.Errorf("ReplaceAudio(nil id source) = %v, want ErrIDSourceRequired", err)
	}
}

func TestMarkReady_MintsTheAudioVersionFromTheInjectedSource(t *testing.T) {
	track, err := domain.NewTrack(domain.NewTrackInput{UserId: ids.NewUserId(ids.Real()), Title: "Title", Artist: "Artist", Album: "Album"}, clock.Now, idstest.Sequence())
	if err != nil {
		t.Fatalf("NewTrack: %v", err)
	}
	if want := track.ID().String(); want != "00000000-0000-0000-0000-000000000001" {
		t.Fatalf("track id = %s, want the sequence's first draw", want)
	}

	if err := track.MarkReady("s3://bucket/a.opus", idstest.Sequence()); err != nil {
		t.Fatalf("MarkReady: %v", err)
	}
	if track.AudioVersion() != "00000000-0000-0000-0000-000000000001" {
		t.Errorf("AudioVersion = %q, want the injected source's first draw", track.AudioVersion())
	}
}

func TestRevertToPending_RefusesANilClock(t *testing.T) {
	track, err := domain.NewTrack(domain.NewTrackInput{UserId: ids.NewUserId(ids.Real()), Title: "Title", Artist: "Artist", Album: "Album"}, clock.Now, ids.Real)
	if err != nil {
		t.Fatalf("NewTrack: %v", err)
	}
	if err := track.MarkFailed("boom"); err != nil {
		t.Fatalf("MarkFailed: %v", err)
	}

	if err := track.RevertToPending(nil); !errors.Is(err, domain.ErrTrackTimestampClockRequired) {
		t.Fatalf("RevertToPending(nil clock) = %v, want ErrTrackTimestampClockRequired", err)
	}
}

func TestNewTrack_StampsAddedAtFromTheInjectedClock(t *testing.T) {
	pinned := time.Date(2026, 11, 26, 10, 0, 0, 0, time.UTC)

	track, err := domain.NewTrack(domain.NewTrackInput{UserId: ids.NewUserId(ids.Real()), Title: "Title", Artist: "Artist", Album: "Album"}, func() time.Time { return pinned }, ids.Real)
	if err != nil {
		t.Fatalf("NewTrack: %v", err)
	}
	if !track.AddedAt().Equal(pinned) {
		t.Errorf("AddedAt = %v, want the injected %v", track.AddedAt(), pinned)
	}
}

func TestRevertToPending_StampsTheStartFromTheInjectedClock(t *testing.T) {
	pinned := time.Date(2026, 11, 26, 11, 0, 0, 0, time.UTC)
	track, err := domain.NewTrack(domain.NewTrackInput{UserId: ids.NewUserId(ids.Real()), Title: "Title", Artist: "Artist", Album: "Album"}, clock.Now, ids.Real)
	if err != nil {
		t.Fatalf("NewTrack: %v", err)
	}
	if err := track.MarkFailed("boom"); err != nil {
		t.Fatalf("MarkFailed: %v", err)
	}

	if err := track.RevertToPending(func() time.Time { return pinned }); err != nil {
		t.Fatalf("RevertToPending: %v", err)
	}
	if track.AcquisitionStartedAt() == nil || !track.AcquisitionStartedAt().Equal(pinned) {
		t.Errorf("AcquisitionStartedAt = %v, want the injected %v", track.AcquisitionStartedAt(), pinned)
	}
}

func TestTrack_RelabelAsRecordingRefusesAnImplausibleYearAndChangesNothing(t *testing.T) {
	t.Parallel()
	frozen := func() time.Time { return time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC) }
	for name, year := range map[string]int{"before recorded music": 1859, "far future": 2028, "negative": -5} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			track := studioLabelledTrack(t)
			before := *track

			err := track.RelabelAsRecording(reRecordingMBID, "Title", "Album", year, "IETLH2500023", music.KnownTrackLength(194), frozen)

			if !errors.Is(err, domain.NewValidationError("year is implausible")) {
				t.Fatalf("err = %v, want a validation error", err)
			}
			if !reflect.DeepEqual(*track, before) {
				t.Errorf("track changed on a refused relabel: %+v", *track)
			}
		})
	}
}

func TestTrack_RelabelAsRecordingAcceptsTheBoundaryYears(t *testing.T) {
	t.Parallel()
	frozen := func() time.Time { return time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC) }
	for _, year := range []int{1860, 2027} {
		track := studioLabelledTrack(t)
		if err := track.RelabelAsRecording(reRecordingMBID, "Title", "Album", year, "", music.TrackLength{}, frozen); err != nil {
			t.Errorf("year %d: %v", year, err)
		}
	}
}

func TestTrack_NewYearAndRelabelJudgeTheYearByOneRule(t *testing.T) {
	t.Parallel()
	frozen := func() time.Time { return time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC) }
	cases := []struct {
		year      int
		plausible bool
	}{
		{-5, false}, {1859, false}, {1860, true}, {1984, true}, {2027, true}, {2028, false},
	}
	for _, tc := range cases {
		_, newErr := domain.NewYear(tc.year, frozen())
		relabelErr := studioLabelledTrack(t).RelabelAsRecording(reRecordingMBID, "Title", "Album", tc.year, "", music.TrackLength{}, frozen)

		for name, err := range map[string]error{"NewYear": newErr, "RelabelAsRecording": relabelErr} {
			if tc.plausible && err != nil {
				t.Errorf("%s year %d: %v, want it accepted", name, tc.year, err)
			}
			if !tc.plausible && !errors.Is(err, domain.NewValidationError("year is implausible")) {
				t.Errorf("%s year %d: err = %v, want the implausible-year validation error", name, tc.year, err)
			}
		}
	}
}

func TestTrack_NewTrackStoresTheOptionalMetadataItWasGiven(t *testing.T) {
	t.Parallel()
	artwork, genre, isrc, key := "https://img.example/a.jpg", "Pop", "USAM18490008", "idem-1"
	yearValue, numberValue := domain.Year(1984), domain.TrackNumber(4)
	year, number := yearValue.Int(), numberValue.Int()
	featured := []domain.FeaturedArtist{{Name: "Guest", Role: domain.RoleFeatured}}
	frozen := func() time.Time { return time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC) }

	track, err := domain.NewTrack(domain.NewTrackInput{
		UserId: ids.NewUserId(ids.Real()), Title: "Title", Artist: "Artist", Album: "Album",
		ArtworkURL: &artwork, Year: &yearValue, Genre: &genre, TrackNumber: &numberValue, ISRC: &isrc,
		FeaturedArtists: featured, IdempotencyKey: &key,
	}, frozen, ids.Real)
	if err != nil {
		t.Fatal(err)
	}

	if *track.ArtworkURL() != artwork || *track.Year() != year || *track.Genre() != genre ||
		*track.TrackNumber() != number || *track.ISRC() != isrc || *track.IdempotencyKey() != key {
		t.Errorf("optional metadata not stored: %+v", track.Snapshot())
	}
	if !reflect.DeepEqual(track.FeaturedArtists(), featured) {
		t.Errorf("FeaturedArtists = %+v, want %+v", track.FeaturedArtists(), featured)
	}
}

func TestTrack_AccessorsHandOutCopiesSoACallerCannotChangeTheTrack(t *testing.T) {
	t.Parallel()
	year := 1984
	track := librarytest.RestoreTrack(librarytest.TrackSnapshot{
		Year:            &year,
		FeaturedArtists: []domain.FeaturedArtist{{Name: "Guest"}},
		CatalogSources:  []domain.CatalogSource{{Provider: "itunes", ExternalID: "1"}},
		EvidenceJSON:    []byte(`{"a":1}`),
	})

	*track.Year() = 1
	track.FeaturedArtists()[0].Name = "Changed"
	track.CatalogSources()[0].Provider = "changed"
	track.EvidenceJSON()[0] = 'X'
	year = 2

	if *track.Year() != 1984 || track.FeaturedArtists()[0].Name != "Guest" ||
		track.CatalogSources()[0].Provider != "itunes" || string(track.EvidenceJSON()) != `{"a":1}` {
		t.Errorf("track changed through an accessor or the restored snapshot: %+v", track.Snapshot())
	}
}

func TestTrack_SnapshotRoundTripsEveryPersistedField(t *testing.T) {
	t.Parallel()
	artwork, genre, albumArtist, audioRef, failure := "https://img/a.jpg", "Rock", "Bryan Adams", "ref-1", "no match"
	idempotencyKey, provenance, sourceURL, trackNumber := "key-1", "verified", "https://src/1", 3
	confidence, explicit, started, duration := 0.9, true, time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), music.KnownTrackLength(201.5)
	track := librarytest.AmendTrack(studioLabelledTrack(t), func(s *librarytest.TrackSnapshot) {
		s.Duration = duration
		s.ArtworkURL, s.Genre, s.AlbumArtist, s.AudioRef, s.FailureReason = &artwork, &genre, &albumArtist, &audioRef, &failure
		s.IdempotencyKey, s.DownloadProvenance, s.AudioSourceURL, s.TrackNumber = &idempotencyKey, &provenance, &sourceURL, &trackNumber
		s.ConfidenceScore, s.CatalogExplicit, s.AcquisitionStartedAt = &confidence, &explicit, &started
		s.DownloadStatus = domain.AcquisitionFailed
		s.AudioVersion = "v2"
		s.EvidenceJSON = []byte(`{"grade":"A"}`)
		s.FeaturedArtists = []domain.FeaturedArtist{{Name: "Guest", MBID: "mbid", DeezerID: 9, Role: "feat"}}
		s.CatalogSources = []domain.CatalogSource{{Provider: "itunes", ExternalID: "1", URL: "https://itunes/1"}}
		s.AudioLengthMismatch = true
		s.Version = 7
		s.AcquisitionFence = 4
	})
	snapshot := track.Snapshot()
	fields := reflect.ValueOf(snapshot)
	for i := range fields.NumField() {
		if fields.Field(i).IsZero() {
			t.Fatalf("the test leaves TrackSnapshot.%s zero, so it cannot prove the field round-trips", fields.Type().Field(i).Name)
		}
	}

	restored := librarytest.RestoreTrack(snapshot)

	if !reflect.DeepEqual(restored.Snapshot(), track.Snapshot()) {
		t.Errorf("snapshot changed across a restore:\n got %+v\nwant %+v", restored.Snapshot(), track.Snapshot())
	}
}

func TestTrack_RelabelAsRecordingRefusesANilClock(t *testing.T) {
	t.Parallel()
	track := studioLabelledTrack(t)

	err := track.RelabelAsRecording(reRecordingMBID, "Title", "Album", 2025, "", music.TrackLength{}, nil)

	if !errors.Is(err, domain.ErrTrackTimestampClockRequired) {
		t.Errorf("err = %v, want ErrTrackTimestampClockRequired", err)
	}
}
