package shell_test

import (
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/core"
	"altune/api/library/internal/shell"
	"altune/api/library/librarytest"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"context"
	"strings"
	"testing"
)

func TestLibraryLensService_RejectsNegativeOffset(t *testing.T) {
	svc := shell.NewLibraryLensService(memory.NewTrackRepo())
	query := core.LibraryQuery{Offset: -1}

	cases := []struct {
		name string
		call func() error
	}{
		{"albums", func() error {
			_, err := svc.Albums(t.Context(), librarytest.UserId(), query)
			return errtest.Surface(err)
		}},
		{"artists", func() error {
			_, err := svc.Artists(t.Context(), librarytest.UserId(), query)
			return errtest.Surface(err)
		}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.call()

			if err == nil {
				t.Fatal("expected a validation error for a negative offset")
			}
			librarytest.AssertValidationError(t, err)
			if !strings.Contains(err.Error(), "offset") {
				t.Fatalf("error = %q, want it to mention %q", err.Error(), "offset")
			}
		})
	}
}

func TestLibraryLensService_ArtistsRejectYearSort(t *testing.T) {
	svc := shell.NewLibraryLensService(memory.NewTrackRepo())

	_, err := svc.Artists(t.Context(), librarytest.UserId(), core.LibraryQuery{Sort: core.SortYear})

	if err == nil {
		t.Fatal("expected a validation error for sort=year on artists")
	}
	librarytest.AssertValidationError(t, err)
}

func TestLibraryLensService_ArtistsReportYearSortBeforeOffset(t *testing.T) {
	svc := shell.NewLibraryLensService(memory.NewTrackRepo())

	_, err := svc.Artists(t.Context(), librarytest.UserId(), core.LibraryQuery{Sort: core.SortYear, Offset: -1})

	if err == nil {
		t.Fatal("expected a validation error")
	}
	if !strings.Contains(err.Error(), "year") {
		t.Errorf("error = %q, want the year-sort refusal to win over the offset one", err.Error())
	}
}

func TestLibraryLensService_GroupsOwnedTracks(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	repo := memory.NewTrackRepo()
	librarytest.SeedTrack(t, repo, userId, "One", "Metallica", "And Justice for All")
	librarytest.SeedTrack(t, repo, userId, "Blackened", "Metallica", "And Justice for All")

	albums, err := svcAlbums(ctx, repo, userId)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(albums) != 1 {
		t.Fatalf("albums = %d, want 1", len(albums))
	}
	if albums[0].TrackCount != 2 {
		t.Errorf("TrackCount = %d, want 2", albums[0].TrackCount)
	}

	artists, err := shell.NewLibraryLensService(repo).Artists(ctx, userId, core.LibraryQuery{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(artists) != 1 || artists[0].TrackCount != 2 {
		t.Errorf("artists = %+v, want one artist with 2 tracks", artists)
	}
}

func TestLibraryLensService_ClampsLimit(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()

	cases := []struct {
		name string
		in   int
		want int
	}{
		{"zero defaults to 50", 0, 50},
		{"negative defaults to 50", -5, 50},
		{"in range passes through", 1, 1},
		{"over cap clamps to 2000", 9000, 2000},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			repo := memory.NewTrackRepo()
			svc := shell.NewLibraryLensService(repo)

			if _, err := svc.Albums(ctx, userId, core.LibraryQuery{Limit: c.in}); err != nil {
				t.Fatalf("Albums: %v", err)
			}
			if repo.LastAlbumsQuery.Limit != c.want {
				t.Errorf("albums limit = %d, want %d", repo.LastAlbumsQuery.Limit, c.want)
			}

			if _, err := svc.Artists(ctx, userId, core.LibraryQuery{Limit: c.in}); err != nil {
				t.Fatalf("Artists: %v", err)
			}
			if repo.LastArtistsQuery.Limit != c.want {
				t.Errorf("artists limit = %d, want %d", repo.LastArtistsQuery.Limit, c.want)
			}
		})
	}
}

func svcAlbums(ctx context.Context, repo *memory.TrackRepo, userId ids.UserId) ([]core.AlbumGroup, error) {
	albums, err := shell.NewLibraryLensService(repo).Albums(ctx, userId, core.LibraryQuery{})
	return albums, errtest.Surface(err)
}
