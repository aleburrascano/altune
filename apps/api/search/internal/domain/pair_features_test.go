package domain_test

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/music"
	"math"
	"slices"
	"testing"
)

func feature(t *testing.T, f domain.PairFeatures, name string) float64 {
	t.Helper()
	i := slices.Index(domain.PairFeatureNames(), name)
	if i < 0 {
		t.Fatalf("no feature named %q", name)
	}
	return f[i]
}

func featuresOf(a, b domain.SearchResult) domain.PairFeatures {
	return domain.FeaturesOf(domain.ProfileOf(a), domain.ProfileOf(b))
}

func TestFeaturesOf_TitleSimilarityIsOneForTheSameTitleAndFallsForOtherWords(t *testing.T) {
	a := mkTrack("Halo", "Beyonce", domain.ProviderDeezer, "1", "")
	same := featuresOf(a, mkTrack("HALO", "Beyonce", domain.ProviderITunes, "2", ""))
	other := featuresOf(a, mkTrack("Halo Effect Rising", "Beyonce", domain.ProviderITunes, "2", ""))

	if feature(t, same, "title_token_jaccard") != 1 || math.Abs(feature(t, same, "title_trigram_cosine")-1) > 1e-9 {
		t.Errorf("same title: jaccard %v, cosine %v, want 1 and 1", feature(t, same, "title_token_jaccard"), feature(t, same, "title_trigram_cosine"))
	}
	if feature(t, other, "title_token_jaccard") >= 1 || feature(t, other, "title_trigram_cosine") >= 1 {
		t.Error("a longer title scored as the same title")
	}
}

func TestFeaturesOf_VersionLabelsAndLeadCreditAreComparedAsSets(t *testing.T) {
	a := mkTrack("Halo (Live)", "Beyonce feat. Jay", domain.ProviderDeezer, "1", "")
	b := mkTrack("Halo - Live", "Beyonce", domain.ProviderITunes, "2", "")
	c := mkTrack("Halo", "Someone Else", domain.ProviderITunes, "3", "")

	ab, ac := featuresOf(a, b), featuresOf(a, c)

	if feature(t, ab, "version_labels_equal") != 1 || feature(t, ab, "lead_credit_equal") != 1 {
		t.Errorf("live twice with one lead: %v", ab)
	}
	if feature(t, ac, "version_labels_equal") != 0 || feature(t, ac, "lead_credit_equal") != 0 {
		t.Errorf("live against studio with another lead: %v", ac)
	}
}

func TestFeaturesOf_LengthDateAndTrackCountCarryAKnownFlagSoMissingIsNotAMatch(t *testing.T) {
	a := mkTrack("Halo", "B", domain.ProviderDeezer, "1", "")
	b := mkTrack("Halo", "B", domain.ProviderITunes, "2", "")
	unknown := featuresOf(a, b)
	if feature(t, unknown, "lengths_known") != 0 || feature(t, unknown, "release_dates_known") != 0 || feature(t, unknown, "track_counts_known") != 0 {
		t.Fatalf("unknown values flagged known: %v", unknown)
	}

	a.Duration, b.Duration = music.KnownTrackLength(200), music.KnownTrackLength(203)
	a.ReleaseDate, b.ReleaseDate = "2020-01-01", "2020-01-31"
	a.TrackCount, b.TrackCount = 12, 12
	known := featuresOf(a, b)

	if feature(t, known, "lengths_known") != 1 || math.Abs(feature(t, known, "length_delta_log")-math.Log1p(3)) > 1e-9 {
		t.Errorf("length features: %v", known)
	}
	if feature(t, known, "release_dates_known") != 1 || math.Abs(feature(t, known, "release_delta_days_log")-math.Log1p(30)) > 1e-9 {
		t.Errorf("date features: %v", known)
	}
	if feature(t, known, "track_counts_known") != 1 || feature(t, known, "track_counts_equal") != 1 {
		t.Errorf("track count features: %v", known)
	}
}

func TestFeaturesOf_RecordTypeAndExplicitDisagreeOnlyWhenBothAreKnown(t *testing.T) {
	yes, no := domain.BoolPtr(true), domain.BoolPtr(false)
	a := mkAlbum("X", "A", domain.ProviderDeezer, "1", "")
	b := mkAlbum("X", "A", domain.ProviderITunes, "2", "")
	a.RecordType, a.Explicit = domain.RecordTypeAlbum, yes

	if f := featuresOf(a, b); feature(t, f, "record_types_agree") != 1 || feature(t, f, "explicit_agree") != 1 {
		t.Errorf("one side unknown: %v", f)
	}
	b.RecordType, b.Explicit = domain.RecordTypeSingle, no
	if f := featuresOf(a, b); feature(t, f, "record_types_agree") != 0 || feature(t, f, "explicit_agree") != 0 {
		t.Errorf("both known and different: %v", f)
	}
}

func TestFeaturesOf_OwnIDsDifferWhenAProviderListsTwoIDsAndNoSharedOne(t *testing.T) {
	a := mkAlbum("X", "A", domain.ProviderDeezer, "1", "")
	same := mkAlbum("X", "A", domain.ProviderDeezer, "1", "")
	other := mkAlbum("X", "A", domain.ProviderDeezer, "2", "")
	elsewhere := mkAlbum("X", "A", domain.ProviderSpotify, "9", "")

	if feature(t, featuresOf(a, same), "own_ids_differ") != 0 || feature(t, featuresOf(a, elsewhere), "own_ids_differ") != 0 {
		t.Error("the same id, or ids of different providers, counted as rival ids")
	}
	if feature(t, featuresOf(a, other), "own_ids_differ") != 1 {
		t.Error("two ids of one provider did not count as rival ids")
	}
}

func TestPairFeatureNames_HasOneNamePerFeatureValue(t *testing.T) {
	var f domain.PairFeatures
	if len(domain.PairFeatureNames()) != len(f) {
		t.Fatalf("%d names for %d features", len(domain.PairFeatureNames()), len(f))
	}
}

func TestCandidates_NearFindsItemsSharingATitleWordOrAGlobalIDAndNothingElse(t *testing.T) {
	near := domain.NewCandidates()
	first := domain.ProfileOf(mkTrack("Blue Moon", "A", domain.ProviderDeezer, "1", ""))
	second := domain.ProfileOf(mkTrack("Red Sun", "A", domain.ProviderDeezer, "2", "USSM10800009"))
	third := domain.ProfileOf(mkTrack("Green Hill", "A", domain.ProviderDeezer, "3", ""))
	near.Add(0, first)
	near.Add(1, second)
	near.Add(2, third)

	if got := near.Near(domain.ProfileOf(mkTrack("Moon River", "B", domain.ProviderITunes, "9", ""))); !slices.Equal(got, []int{0}) {
		t.Errorf("by shared word: %v, want [0]", got)
	}
	if got := near.Near(domain.ProfileOf(mkTrack("Unrelated", "B", domain.ProviderITunes, "9", "USSM10800009"))); !slices.Equal(got, []int{1}) {
		t.Errorf("by shared ISRC: %v, want [1]", got)
	}
	if got := near.Near(domain.ProfileOf(mkTrack("Nothing Common", "B", domain.ProviderITunes, "9", ""))); len(got) != 0 {
		t.Errorf("by nothing: %v, want none", got)
	}
}
