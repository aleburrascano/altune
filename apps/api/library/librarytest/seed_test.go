package librarytest_test

import (
	"altune/api/library/librarytest"
	"strconv"
	"testing"
)

func TestSeedPlaylist_StampsTheSameSeedsAtTheSameTimesEveryRun(t *testing.T) {
	first, second := librarytest.NewPlaylistRepo(), librarytest.NewPlaylistRepo()

	for i := range 3 {
		name := "Seed " + strconv.Itoa(i)
		inFirst := librarytest.SeedPlaylist(t, first, librarytest.UserId(), name)
		inSecond := librarytest.SeedPlaylist(t, second, librarytest.UserId(), name)

		if !inSecond.CreatedAt.Equal(inFirst.CreatedAt) {
			t.Fatalf("seed %q is stamped %v in one fresh repo and %v in another, want one stamp so every run lists the seeds alike", name, inFirst.CreatedAt, inSecond.CreatedAt)
		}
	}
}

func TestSeedPlaylist_StampsEachSeedNewerThanTheSeedBefore(t *testing.T) {
	repo := librarytest.NewPlaylistRepo()
	before := librarytest.SeedPlaylist(t, repo, librarytest.UserId(), "Seed 0")

	for i := 1; i < 3; i++ {
		seed := librarytest.SeedPlaylist(t, repo, librarytest.UserId(), "Seed "+strconv.Itoa(i))

		if !seed.CreatedAt.After(before.CreatedAt) {
			t.Fatalf("seed %d is stamped %v, the stamp of seed %d, want it newer so a list sorted by recency keeps the seed order", i, seed.CreatedAt, i-1)
		}
		before = seed
	}
}
