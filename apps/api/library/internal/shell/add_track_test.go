package shell_test

import (
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/core"
	"altune/api/library/internal/shell"
	"altune/api/library/librarytest"
	"altune/api/shared/clock"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const (
	addTrackScheduleBound = 5 * time.Second
	smallLibraryCap       = 2
)

func strptr(s string) *string { return &s }

func capInput(title string, key *string) shell.AddTrackInput {
	return shell.AddTrackInput{Title: title, Artist: "Artist", Album: "Album", IdempotencyKey: key}
}

func newCappedService() (*shell.AddTrackService, *memory.TrackRepo) {
	repo := memory.NewCappedTrackRepo(smallLibraryCap)
	return shell.MustNewAddTrackService(repo, memory.NewTrackEvents(events.NoopPublisher()), &memory.Scheduler{}, clock.Now, ids.Real), repo
}

func TestAddTrack_RejectsPastUserCap(t *testing.T) {
	userId := librarytest.UserId()
	svc, repo := newCappedService()
	for i := range smallLibraryCap {
		if _, err := svc.Execute(t.Context(), userId, capInput(fmt.Sprintf("Track %d", i), nil)); err != nil {
			t.Fatalf("save %d: %v", i, err)
		}
	}

	out, err := svc.Execute(t.Context(), userId, capInput("One Too Many", nil))

	if !errors.Is(err, core.ErrLibraryFull) {
		t.Fatalf("error = %v, want ErrLibraryFull", err)
	}
	if out != nil {
		t.Fatalf("output = %+v, want nil", out)
	}
	if len(repo.Tracks) != smallLibraryCap {
		t.Fatalf("stored tracks = %d, want %d: the refused save must not insert", len(repo.Tracks), smallLibraryCap)
	}
}

func TestAddTrack_CapCountsOnlyTheCallersTracks(t *testing.T) {
	svc, _ := newCappedService()
	for i := range smallLibraryCap {
		if _, err := svc.Execute(t.Context(), librarytest.OtherUserId(), capInput(fmt.Sprintf("Theirs %d", i), nil)); err != nil {
			t.Fatalf("other owner save %d: %v", i, err)
		}
	}

	out, err := svc.Execute(t.Context(), librarytest.UserId(), capInput("Mine", nil))
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if !out.Created {
		t.Fatal("Created = false, want true: another owner's full library is not this caller's cap")
	}
}

func TestAddTrack_ReplayOfAKeyedSaveAtTheCapReturnsTheStoredTrack(t *testing.T) {
	userId := librarytest.UserId()
	svc, repo := newCappedService()
	first, err := svc.Execute(t.Context(), userId, capInput("Keyed", strptr("save-at-cap")))
	if err != nil {
		t.Fatalf("first save: %v", err)
	}
	if _, err := svc.Execute(t.Context(), userId, capInput("Filler", nil)); err != nil {
		t.Fatalf("filler save: %v", err)
	}

	replay, err := svc.Execute(t.Context(), userId, capInput("Keyed", strptr("save-at-cap")))
	if err != nil {
		t.Fatalf("replay at the cap: %v, want the stored track", err)
	}
	if replay.Created || replay.Track.ID() != first.Track.ID() {
		t.Fatalf("replay = created %v id %s, want created false id %s", replay.Created, replay.Track.ID(), first.Track.ID())
	}
	if len(repo.Tracks) != smallLibraryCap {
		t.Fatalf("stored tracks = %d, want %d", len(repo.Tracks), smallLibraryCap)
	}
}

func TestAddTrackService_IdempotencyKeyReturnsExisting(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	repo := memory.NewTrackRepo()
	svc := shell.MustNewAddTrackService(repo, memory.NewTrackEvents(events.NoopPublisher()), &memory.Scheduler{}, clock.Now, ids.Real)
	key := "save-abc-123"

	first, err := svc.Execute(ctx, userId, shell.AddTrackInput{
		Title: "One", Artist: "Artist", Album: "Album", IdempotencyKey: strptr(key),
	})
	if err != nil {
		t.Fatalf("first Execute: %v", err)
	}
	if !first.Created {
		t.Fatalf("first Created = false, want true")
	}

	second, err := svc.Execute(ctx, userId, shell.AddTrackInput{
		Title: "Different Title", Artist: "Other", Album: "Other", IdempotencyKey: strptr(key),
	})
	if err != nil {
		t.Fatalf("second Execute: %v", err)
	}
	if second.Created {
		t.Fatalf("second Created = true, want false (same key must collapse)")
	}
	if second.Track.ID() != first.Track.ID() {
		t.Fatalf("second track id = %s, want first %s", second.Track.ID(), first.Track.ID())
	}
	if len(repo.Tracks) != 1 {
		t.Fatalf("stored tracks = %d, want 1", len(repo.Tracks))
	}
}

func TestAddTrackService_RejectsEmptyIdempotencyKey(t *testing.T) {
	ctx := t.Context()
	repo := memory.NewTrackRepo()
	svc := shell.MustNewAddTrackService(repo, memory.NewTrackEvents(events.NoopPublisher()), &memory.Scheduler{}, clock.Now, ids.Real)

	_, err := svc.Execute(ctx, librarytest.UserId(), shell.AddTrackInput{
		Title: "T", Artist: "A", Album: "Al", IdempotencyKey: strptr(""),
	})
	if err == nil || !strings.Contains(err.Error(), "idempotency_key must not be empty") {
		t.Fatalf("err = %v, want empty idempotency_key validation error", err)
	}
}

func TestAddTrackService_Execute(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	errRepo := errors.New("db connection lost")

	tests := []struct {
		name        string
		input       shell.AddTrackInput
		setup       func(*memory.TrackRepo)
		wantCreated bool
		wantTitle   string
		wantErr     string
	}{
		{
			name:        "new track is created",
			input:       shell.AddTrackInput{Title: "Track", Artist: "Artist", Album: "Album"},
			wantCreated: true,
			wantTitle:   "Track",
		},
		{
			name:  "duplicate returns existing track not created",
			input: shell.AddTrackInput{Title: "Existing", Artist: "Artist", Album: "Album"},
			setup: func(repo *memory.TrackRepo) {
				librarytest.SeedTrack(t, repo, userId, "Existing", "Artist", "Album")
			},
			wantCreated: false,
			wantTitle:   "Existing",
		},
		{
			name:    "empty title returns validation error",
			input:   shell.AddTrackInput{Title: "", Artist: "Artist", Album: "Album"},
			wantErr: "track title required",
		},
		{
			name:    "empty artist returns validation error",
			input:   shell.AddTrackInput{Title: "Track", Artist: "", Album: "Album"},
			wantErr: "track artist required",
		},
		{
			name:  "repo error propagates",
			input: shell.AddTrackInput{Title: "Track", Artist: "Artist", Album: "Album"},
			setup: func(repo *memory.TrackRepo) {
				repo.ErrOnAdd = errRepo
			},
			wantErr: "db connection lost",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := memory.NewTrackRepo()
			if tt.setup != nil {
				tt.setup(repo)
			}
			svc := shell.MustNewAddTrackService(repo, memory.NewTrackEvents(events.NoopPublisher()), &memory.Scheduler{}, clock.Now, ids.Real)

			out, err := svc.Execute(ctx, userId, tt.input)

			if librarytest.RefusedWithText(t, err, tt.wantErr) {
				return
			}
			if out.Created != tt.wantCreated {
				t.Errorf("Created = %v, want %v", out.Created, tt.wantCreated)
			}
			requireOutputTitle(t, out, tt.wantTitle)
		})
	}
}

func requireOutputTitle(t *testing.T, out *shell.AddTrackOutput, wantTitle string) {
	t.Helper()
	if out.Track == nil {
		t.Fatal("expected non-nil Track in output")
	}
	if out.Track.Title() != wantTitle {
		t.Errorf("Track.Title = %q, want %q", out.Track.Title(), wantTitle)
	}
}

func TestAddTrackService_RefusedScheduleFailsTrack(t *testing.T) {
	ctx := t.Context()
	repo := memory.NewTrackRepo()
	sched := &memory.Scheduler{Err: errors.New("acquisition queue is full")}
	pub := &memory.RecordingPlaylistPublisher{}
	svc := shell.MustNewAddTrackService(repo, memory.NewTrackEvents(pub), sched, clock.Now, ids.Real)

	out, err := svc.Execute(ctx, librarytest.UserId(), shell.AddTrackInput{Title: "Track", Artist: "Artist", Album: "Album"})
	if err != nil {
		t.Fatalf("Execute = %v, want the track created despite the refused schedule", err)
	}
	if len(sched.TrackIds) != 1 {
		t.Fatalf("schedule attempts = %d, want 1", len(sched.TrackIds))
	}

	stored, _ := repo.GetByID(ctx, out.Track.ID(), out.Track.UserId())
	if stored == nil || stored.DownloadStatus() != core.AcquisitionFailed {
		t.Fatalf("stored track = %+v, want failed (not stranded pending)", stored)
	}
	if stored.FailureReason() == nil || *stored.FailureReason() != string(music.FailureAcquisitionRefused) {
		t.Errorf("failure reason = %v, want %q", stored.FailureReason(), music.FailureAcquisitionRefused)
	}
	if stored.AcquisitionStartedAt() != nil {
		t.Error("in-flight marker left set on a track whose job was never queued")
	}
	if got := pub.LastFields(events.TypeTrackAcquisitionFailed); got == nil || got["reason"] != string(music.FailureAcquisitionRefused) {
		t.Errorf("track_acquisition_failed payload = %v, want reason %q", got, music.FailureAcquisitionRefused)
	}
}

func TestAddTrackService_RefusedScheduleUnpersistedStaysPending(t *testing.T) {
	ctx := t.Context()
	repo := memory.NewTrackRepo()
	repo.ErrOnUpdate = errors.New("db down")
	pub := &memory.RecordingPlaylistPublisher{}
	sched := &memory.Scheduler{Err: errors.New("acquisition queue is full")}
	svc := shell.MustNewAddTrackService(repo, memory.NewTrackEvents(pub), sched, clock.Now, ids.Real)

	out, err := svc.Execute(ctx, librarytest.UserId(), shell.AddTrackInput{Title: "Track", Artist: "Artist", Album: "Album"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if out.Track.DownloadStatus() != core.AcquisitionPending || out.Track.AcquisitionStartedAt() == nil {
		t.Errorf("returned track = %v (started_at %v), want pending as stored", out.Track.DownloadStatus(), out.Track.AcquisitionStartedAt())
	}
	if pub.Last(events.TypeTrackAcquisitionFailed) != nil {
		t.Error("published track_acquisition_failed for a failure that was never persisted")
	}
}

func TestAddTrackService_AcceptedScheduleLeavesTrackPending(t *testing.T) {
	ctx := t.Context()
	repo := memory.NewTrackRepo()
	pub := &memory.RecordingPlaylistPublisher{}
	svc := shell.MustNewAddTrackService(repo, memory.NewTrackEvents(pub), &memory.Scheduler{}, clock.Now, ids.Real)

	out, err := svc.Execute(ctx, librarytest.UserId(), shell.AddTrackInput{Title: "Track", Artist: "Artist", Album: "Album"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if out.Track.DownloadStatus() != core.AcquisitionPending {
		t.Errorf("status = %v, want pending while the queued job runs", out.Track.DownloadStatus())
	}
	if pub.Last(events.TypeTrackAcquisitionFailed) != nil {
		t.Error("published track_acquisition_failed for an accepted schedule")
	}
}

func TestAddTrackService_SchedulesTheTrackThatCarriesItsSourceURL(t *testing.T) {
	ctx := t.Context()
	repo := memory.NewTrackRepo()
	sched := &memory.Scheduler{}
	svc := shell.MustNewAddTrackService(repo, memory.NewTrackEvents(events.NoopPublisher()), sched, clock.Now, ids.Real)

	scURL := "https://soundcloud.com/liltecca/fell-in-love"
	if _, err := svc.Execute(ctx, librarytest.UserId(), shell.AddTrackInput{
		Title:     "Fell In Love",
		Artist:    "Lil Tecca",
		SourceURL: &scURL,
	}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(sched.TrackIds) != 1 {
		t.Fatalf("scheduled %v, want the one new track", sched.TrackIds)
	}
	if got := soundCloudURLOf(t, repo, sched.TrackIds[0]); got != scURL {
		t.Fatalf("scheduled track's SoundCloud source = %q, want %q", got, scURL)
	}
}

func TestAddTrackService_NoSourceURL_SchedulesATrackWithNoSoundCloudSource(t *testing.T) {
	ctx := t.Context()
	repo := memory.NewTrackRepo()
	sched := &memory.Scheduler{}
	svc := shell.MustNewAddTrackService(repo, memory.NewTrackEvents(events.NoopPublisher()), sched, clock.Now, ids.Real)

	if _, err := svc.Execute(ctx, librarytest.UserId(), shell.AddTrackInput{Title: "Some Track", Artist: "Some Artist"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(sched.TrackIds) != 1 {
		t.Fatalf("scheduled %v, want the one new track", sched.TrackIds)
	}
	if got := soundCloudURLOf(t, repo, sched.TrackIds[0]); got != "" {
		t.Fatalf("scheduled track's SoundCloud source = %q, want none", got)
	}
}

func soundCloudURLOf(t *testing.T, repo *memory.TrackRepo, id core.TrackId) string {
	t.Helper()
	track, err := repo.GetByID(t.Context(), id, librarytest.UserId())
	if err != nil {
		t.Fatalf("GetByID(%s): %v", id, err)
	}
	for _, source := range track.CatalogSources() {
		if source.Provider == "soundcloud" {
			return source.URL
		}
	}
	return ""
}

func assertRejectedBeforePersistence(t *testing.T, input shell.AddTrackInput, wantErr string) {
	t.Helper()
	repo := memory.NewTrackRepo()
	out, err := shell.MustNewAddTrackService(repo, memory.NewTrackEvents(events.NoopPublisher()), &memory.Scheduler{}, clock.Now, ids.Real).Execute(t.Context(), librarytest.UserId(), input)

	if err == nil {
		t.Fatalf("expected a validation error, got nil (out=%+v)", out)
	}
	librarytest.AssertValidationError(t, err)
	if !strings.Contains(err.Error(), wantErr) {
		t.Fatalf("error = %q, want it to mention %q", err.Error(), wantErr)
	}
	if len(repo.Tracks) != 0 {
		t.Fatalf("stored %d tracks, want the invalid track rejected before persistence", len(repo.Tracks))
	}
}

func TestAddTrackService_ValidatesRanges(t *testing.T) {
	zeroTrackNumber := 0
	negTrackNumber := -3
	hugeTrackNumber := 3000000000
	farFutureYear := clock.Now().UTC().Year() + 50
	ancientYear := 1000
	plausibleDuration := music.KnownTrackLength(215)

	tests := []struct {
		name    string
		mutate  func(*shell.AddTrackInput)
		wantErr string
	}{
		{"zero track number is rejected", func(in *shell.AddTrackInput) { in.TrackNumber = &zeroTrackNumber }, "track_number"},
		{"negative track number is rejected", func(in *shell.AddTrackInput) { in.TrackNumber = &negTrackNumber }, "track_number"},
		{"out-of-range track number is rejected", func(in *shell.AddTrackInput) { in.TrackNumber = &hugeTrackNumber }, "track_number"},
		{"far-future year is rejected", func(in *shell.AddTrackInput) { in.Year = &farFutureYear }, "year"},
		{"ancient year is rejected", func(in *shell.AddTrackInput) { in.Year = &ancientYear }, "year"},
		{"a plausible duration does not excuse an ancient year", func(in *shell.AddTrackInput) {
			in.Duration = plausibleDuration
			in.Year = &ancientYear
		}, "year"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := shell.AddTrackInput{Title: "Track", Artist: "Artist", Album: "Album"}
			tt.mutate(&input)
			assertRejectedBeforePersistence(t, input, tt.wantErr)
		})
	}
}

func TestAddTrackService_YearCeilingSitsOneYearPastTheClock(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	pinned := time.Date(2026, 9, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		year       int
		wantStored int
	}{
		{name: "the year after the clock's is accepted", year: 2027, wantStored: 1},
		{name: "two years after the clock's is rejected", year: 2028, wantStored: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := memory.NewTrackRepo()
			svc := shell.MustNewAddTrackService(repo, memory.NewTrackEvents(events.NoopPublisher()), &memory.Scheduler{}, func() time.Time { return pinned }, ids.Real)
			input := shell.AddTrackInput{Title: "Track", Artist: "Artist", Album: "Album", Year: &tt.year}

			_, err := svc.Execute(ctx, userId, input)

			switch {
			case tt.wantStored == 0:
				librarytest.AssertValidationError(t, err)
			case err != nil:
				t.Fatalf("unexpected error: %v", err)
			}
			if len(repo.Tracks) != tt.wantStored {
				t.Fatalf("stored %d tracks, want %d for year %d", len(repo.Tracks), tt.wantStored, tt.year)
			}
		})
	}
}

func TestNewAddTrackService_RefusesAMissingCollaborator(t *testing.T) {
	repo := memory.NewTrackRepo()
	pub := memory.NewTrackEvents(events.NoopPublisher())
	sched := &memory.Scheduler{}
	tests := []struct {
		name string
		make func() (*shell.AddTrackService, error)
		want error
	}{
		{"repository", func() (*shell.AddTrackService, error) {
			return shell.NewAddTrackService(nil, pub, sched, clock.Now, ids.Real)
		}, core.ErrTrackCollaboratorRequired},
		{"events", func() (*shell.AddTrackService, error) {
			return shell.NewAddTrackService(repo, nil, sched, clock.Now, ids.Real)
		}, core.ErrTrackCollaboratorRequired},
		{"scheduler", func() (*shell.AddTrackService, error) {
			return shell.NewAddTrackService(repo, pub, nil, clock.Now, ids.Real)
		}, core.ErrTrackCollaboratorRequired},
		{"clock", func() (*shell.AddTrackService, error) {
			return shell.NewAddTrackService(repo, pub, sched, nil, ids.Real)
		}, core.ErrTrackClockRequired},
		{"id source", func() (*shell.AddTrackService, error) {
			return shell.NewAddTrackService(repo, pub, sched, clock.Now, nil)
		}, core.ErrTrackIDSourceRequired},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, err := tt.make()

			if !errors.Is(err, tt.want) || svc != nil {
				t.Fatalf("construction without %s = (%v, %v), want %v and no service", tt.name, svc, err, tt.want)
			}
			if !strings.Contains(err.Error(), "NewAddTrackService") {
				t.Fatalf("error %q does not name the constructor", err)
			}
		})
	}
}

func TestMustNewAddTrackService_PanicsOnANilClock(t *testing.T) {
	timingtest.ExpectPanic(t, "MustNewAddTrackService accepted a nil clock", func() {
		shell.MustNewAddTrackService(memory.NewTrackRepo(), memory.NewTrackEvents(events.NoopPublisher()), &memory.Scheduler{}, nil, ids.Real)
	})
}

func TestAddTrackService_ValidatesFreeFormFields(t *testing.T) {
	oversized := strings.Repeat("x", 301)
	malformedURL := "not a url"
	schemelessURL := "example.com/song.mp3"
	ftpURL := "ftp://example.com/song.mp3"
	metadataURL := "http://169.254.169.254/latest/meta-data/"
	loopbackURL := "http://127.0.0.1/admin"

	tests := []struct {
		name    string
		mutate  func(*shell.AddTrackInput)
		wantErr string
	}{
		{"oversized artwork_url is rejected", func(in *shell.AddTrackInput) { in.ArtworkURL = &oversized }, "artwork_url"},
		{"oversized album is rejected", func(in *shell.AddTrackInput) { in.Album = oversized }, "album"},
		{"oversized genre is rejected", func(in *shell.AddTrackInput) { in.Genre = &oversized }, "genre"},
		{"oversized album_artist is rejected", func(in *shell.AddTrackInput) { in.AlbumArtist = &oversized }, "album_artist"},
		{"oversized isrc is rejected", func(in *shell.AddTrackInput) { in.ISRC = &oversized }, "isrc"},
		{"malformed source_url is rejected", func(in *shell.AddTrackInput) { in.SourceURL = &malformedURL }, "source_url"},
		{"schemeless source_url is rejected", func(in *shell.AddTrackInput) { in.SourceURL = &schemelessURL }, "source_url"},
		{"non-http source_url is rejected", func(in *shell.AddTrackInput) { in.SourceURL = &ftpURL }, "source_url"},
		{"metadata-endpoint source_url is rejected", func(in *shell.AddTrackInput) { in.SourceURL = &metadataURL }, "source_url must target a public host"},
		{"loopback source_url is rejected", func(in *shell.AddTrackInput) { in.SourceURL = &loopbackURL }, "source_url must target a public host"},
		{"oversized source_url is rejected", func(in *shell.AddTrackInput) { in.SourceURL = &oversized }, "source_url"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := shell.AddTrackInput{Title: "Track", Artist: "Artist", Album: "Album"}
			tt.mutate(&input)
			assertRejectedBeforePersistence(t, input, tt.wantErr)
		})
	}
}

func TestAddTrackService_AcceptsValidFreeFormFields(t *testing.T) {
	artwork := "https://cdn.example.com/art.jpg"
	genre := "Jazz"
	albumArtist := "Various Artists"
	isrc := "USUM71703861"
	sourceURL := "https://example.com/song.mp3"

	out, err := shell.MustNewAddTrackService(memory.NewTrackRepo(), memory.NewTrackEvents(events.NoopPublisher()), &memory.Scheduler{}, clock.Now, ids.Real).Execute(t.Context(), librarytest.UserId(), shell.AddTrackInput{
		Title:       "Track",
		Artist:      "Artist",
		Album:       "Album",
		ArtworkURL:  &artwork,
		Genre:       &genre,
		AlbumArtist: &albumArtist,
		ISRC:        &isrc,
		SourceURL:   &sourceURL,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Track.ArtworkURL() == nil || *out.Track.ArtworkURL() != artwork {
		t.Errorf("ArtworkURL = %v, want %v", out.Track.ArtworkURL(), artwork)
	}
	if out.Track.ISRC() == nil || *out.Track.ISRC() != isrc {
		t.Errorf("ISRC = %v, want %v", out.Track.ISRC(), isrc)
	}
}

func TestAddTrackService_AcceptsValidRanges(t *testing.T) {
	duration := music.KnownTrackLength(210.5)
	trackNumber := 7
	year := clock.Now().UTC().Year()

	out, err := shell.MustNewAddTrackService(memory.NewTrackRepo(), memory.NewTrackEvents(events.NoopPublisher()), &memory.Scheduler{}, clock.Now, ids.Real).Execute(t.Context(), librarytest.UserId(), shell.AddTrackInput{
		Title:       "Track",
		Artist:      "Artist",
		Album:       "Album",
		Duration:    duration,
		TrackNumber: &trackNumber,
		Year:        &year,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Track.Duration() != duration {
		t.Errorf("Duration = %v, want %v", out.Track.Duration().Seconds(), duration.Seconds())
	}
	if out.Track.TrackNumber() == nil || *out.Track.TrackNumber() != trackNumber {
		t.Errorf("TrackNumber = %v, want %v", out.Track.TrackNumber(), trackNumber)
	}
	if out.Track.Year() == nil || *out.Track.Year() != year {
		t.Errorf("Year = %v, want %v", out.Track.Year(), year)
	}
}

func TestAddTrackService_ScheduleBoundedByTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sched := &memory.StuckScheduler{}
		svc := shell.MustNewAddTrackService(memory.NewTrackRepo(), memory.NewTrackEvents(events.NoopPublisher()), sched, clock.Now, ids.Real)

		start := clock.Now()
		ctx, cancel := context.WithCancel(t.Context())
		go func() { time.Sleep(20 * time.Millisecond); cancel() }()
		if _, err := svc.Execute(ctx, librarytest.UserId(), shell.AddTrackInput{Title: "T", Artist: "A", Album: "B"}); err != nil {
			t.Fatalf("Execute: %v", err)
		}
		memory.AssertScheduleDeadline(t, sched, start, addTrackScheduleBound, clock.Now)
	})
}

func TestAddTrackService_ScheduleTimeoutFailsTrack(t *testing.T) {
	svc := shell.MustNewAddTrackService(memory.NewTrackRepo(), memory.NewTrackEvents(events.NoopPublisher()), &memory.StuckScheduler{}, clock.Now, ids.Real)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()

	out, err := svc.Execute(ctx, librarytest.UserId(), shell.AddTrackInput{Title: "T", Artist: "A", Album: "B"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if out.Track.DownloadStatus() != core.AcquisitionFailed {
		t.Errorf("status = %v, want failed after a timed-out schedule", out.Track.DownloadStatus())
	}
	if out.Track.FailureReason() == nil || *out.Track.FailureReason() != string(music.FailureAcquisitionRefused) {
		t.Errorf("failure reason = %v, want %q", out.Track.FailureReason(), music.FailureAcquisitionRefused)
	}
}

func TestAddTrackService_RefusedScheduleWithFailedPersistLeavesTrackClaimable(t *testing.T) {
	ctx := t.Context()
	repo := memory.NewTrackRepo()
	repo.ErrOnUpdate = errors.New("db down")
	sched := &memory.Scheduler{Err: errors.New("acquisition queue is full")}
	svc := shell.MustNewAddTrackService(repo, memory.NewTrackEvents(events.NoopPublisher()), sched, clock.Now, ids.Real)

	out, err := svc.Execute(ctx, librarytest.UserId(), shell.AddTrackInput{Title: "Track", Artist: "Artist", Album: "Album"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	stored, err := repo.GetByID(ctx, out.Track.ID(), out.Track.UserId())
	if err != nil || stored == nil {
		t.Fatalf("GetByID: track = %v, err = %v", stored, err)
	}
	if stored.DownloadStatus() == core.AcquisitionPending && !repo.Claimable(stored.ID()) {
		t.Fatal("stored track is pending and unclaimable: nothing will ever acquire or fail it")
	}
}

func TestAddTrackService_Execute_KeepsTheClientDurationAsCatalogLength(t *testing.T) {
	duration := music.KnownTrackLength(235)

	out, err := shell.MustNewAddTrackService(memory.NewTrackRepo(), memory.NewTrackEvents(events.NoopPublisher()), &memory.Scheduler{}, clock.Now, ids.Real).Execute(t.Context(), librarytest.UserId(), shell.AddTrackInput{
		Title: "Track", Artist: "Artist", Album: "Album", Duration: duration,
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if out.Track.CatalogDuration() != duration {
		t.Errorf("CatalogDuration = %v, want %v", out.Track.CatalogDuration().Seconds(), duration.Seconds())
	}
	if out.Track.Duration() != duration {
		t.Errorf("Duration = %v, want %v", out.Track.Duration().Seconds(), duration.Seconds())
	}
}

func TestAddTrackService_PinsTheCatalogIdentity(t *testing.T) {
	explicit := false
	mbid := core.MBID("5B11F4CE-A62D-471E-81FC-A69A8278C7DA")
	input := shell.AddTrackInput{
		Title: "Diamonds", Artist: "Rihanna", Album: "Unapologetic",
		CatalogMBID: &mbid, CatalogExplicit: &explicit,
		CatalogSources: []core.CatalogSource{
			{Provider: "deezer", ExternalID: "1"},
			{Provider: "deezer", ExternalID: "1"},
			{Provider: "spotify", ExternalID: "s"},
		},
	}

	out, err := shell.MustNewAddTrackService(memory.NewTrackRepo(), memory.NewTrackEvents(events.NoopPublisher()), &memory.Scheduler{}, clock.Now, ids.Real).Execute(t.Context(), librarytest.UserId(), input)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	got := out.Track
	if got.CatalogMBID() == nil || *got.CatalogMBID() != "5b11f4ce-a62d-471e-81fc-a69a8278c7da" {
		t.Errorf("CatalogMBID = %v, want the lowercased uuid", got.CatalogMBID())
	}
	if got.CatalogExplicit() == nil || *got.CatalogExplicit() {
		t.Errorf("CatalogExplicit = %v, want false", got.CatalogExplicit())
	}
	if len(got.CatalogSources()) != 2 {
		t.Errorf("CatalogSources = %+v, want 2 after dropping the duplicate", got.CatalogSources())
	}
}

func TestAddTrackService_RejectsInvalidCatalogIdentity(t *testing.T) {
	badMBID := core.MBID("not-a-uuid")
	tooMany := make([]core.CatalogSource, core.MaxCatalogSources+1)
	for i := range tooMany {
		tooMany[i] = core.CatalogSource{Provider: "deezer", ExternalID: core.ExternalID(fmt.Sprint(i))}
	}
	tests := []struct {
		name   string
		mutate func(*shell.AddTrackInput)
	}{
		{"bad mbid", func(in *shell.AddTrackInput) { in.CatalogMBID = &badMBID }},
		{"unknown provider", func(in *shell.AddTrackInput) {
			in.CatalogSources = []core.CatalogSource{{Provider: "napster", ExternalID: "1"}}
		}},
		{"too many sources", func(in *shell.AddTrackInput) { in.CatalogSources = tooMany }},
		{"empty external id", func(in *shell.AddTrackInput) {
			in.CatalogSources = []core.CatalogSource{{Provider: "deezer"}}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := memory.NewTrackRepo()
			input := shell.AddTrackInput{Title: "T", Artist: "A", Album: "B"}
			tt.mutate(&input)

			out, err := shell.MustNewAddTrackService(repo, memory.NewTrackEvents(events.NoopPublisher()), &memory.Scheduler{}, clock.Now, ids.Real).Execute(t.Context(), librarytest.UserId(), input)

			librarytest.AssertValidationError(t, err)
			if out != nil || len(repo.Tracks) != 0 {
				t.Fatalf("a refused save must not insert: out=%v stored=%d", out, len(repo.Tracks))
			}
		})
	}
}

func TestAddTrackService_KeepsThePickedSoundCloudURLOnItsCatalogSource(t *testing.T) {
	repo := memory.NewTrackRepo()
	userId := librarytest.UserId()
	pick := "https://soundcloud.com/artist/track"
	input := shell.AddTrackInput{
		Title: "Track", Artist: "Artist", Album: "Album",
		CatalogSources: []core.CatalogSource{{Provider: "deezer", ExternalID: "1"}},
		SourceURL:      &pick,
	}

	out, err := shell.MustNewAddTrackService(repo, memory.NewTrackEvents(events.NoopPublisher()), &memory.Scheduler{}, clock.Now, ids.Real).Execute(t.Context(), userId, input)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	stored, err := repo.GetByID(t.Context(), out.Track.ID(), userId)
	if err != nil || stored == nil {
		t.Fatalf("GetByID: %v, %v", stored, err)
	}
	want := []core.CatalogSource{
		{Provider: "deezer", ExternalID: "1"},
		{Provider: "soundcloud", ExternalID: core.ExternalID(pick), URL: pick},
	}
	if !reflect.DeepEqual(stored.CatalogSources(), want) {
		t.Errorf("CatalogSources = %+v, want %+v", stored.CatalogSources(), want)
	}
}

func TestAddTrackService_FullCatalogSourcesWithPickedSoundCloudURLStillAdds(t *testing.T) {
	repo := memory.NewTrackRepo()
	userId := librarytest.UserId()
	pick := "https://soundcloud.com/artist/track"
	sources := make([]core.CatalogSource, core.MaxCatalogSources)
	for i := range sources {
		sources[i] = core.CatalogSource{Provider: "deezer", ExternalID: core.ExternalID(strconv.Itoa(i + 1))}
	}
	input := shell.AddTrackInput{Title: "Track", Artist: "Artist", Album: "Album", CatalogSources: sources, SourceURL: &pick}

	out, err := shell.MustNewAddTrackService(repo, memory.NewTrackEvents(events.NoopPublisher()), &memory.Scheduler{}, clock.Now, ids.Real).Execute(t.Context(), userId, input)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	stored, err := repo.GetByID(t.Context(), out.Track.ID(), userId)
	if err != nil || stored == nil {
		t.Fatalf("GetByID: %v, %v", stored, err)
	}
	if !reflect.DeepEqual(stored.CatalogSources(), sources) {
		t.Errorf("CatalogSources = %+v, want unchanged", stored.CatalogSources())
	}
}
