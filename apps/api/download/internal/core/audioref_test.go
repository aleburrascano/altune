package core_test

import (
	"altune/api/download/internal/core"
	"altune/api/shared/ids"
	"altune/api/shared/ids/idstest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func collisionRef(title string) string {
	return string(core.NewAudioRef(core.AudioRefParts{UserID: ids.NewUserId(idstest.Named("u")), Artist: "A", Album: "B", Title: title}, "x.mp3"))
}

func TestBuild_DistinctRecordingsNeverShareAKey(t *testing.T) {
	distinct := [][2]string{
		{"Song", "Song (Live)"},
		{"Song (Live)", "Song (Demo)"},
		{"!!!", "???"},
		{"(Untitled)", "!!!"},
	}
	for _, pair := range distinct {
		if collisionRef(pair[0]) == collisionRef(pair[1]) {
			t.Errorf("%q and %q share key %q", pair[0], pair[1], collisionRef(pair[0]))
		}
	}
}

func TestBuild_VariantsOfOneRecordingShareAKey(t *testing.T) {
	if collisionRef("Café Song") != collisionRef("CAFE song") {
		t.Errorf("case/diacritic variants diverged: %q vs %q", collisionRef("Café Song"), collisionRef("CAFE song"))
	}
}

func legacySegment(s string) string {
	return strings.Split(string(core.LegacyAudioRef(core.AudioRefParts{UserID: ids.NewUserId(idstest.Named("u")), Artist: s, Album: "b", Title: "t"}, "x.mp3")), "/")[1]
}

const testAttemptID = "11111111-1111-1111-1111-111111111111"

func longTracks() map[string]core.AudioRefParts {
	return map[string]core.AudioRefParts{
		"ascii": {UserID: ids.NewUserId(idstest.Named("u1")), Artist: strings.Repeat("a", 300), Album: strings.Repeat("b", 300), Title: strings.Repeat("t", 300)},
		"cjk":   {UserID: ids.NewUserId(idstest.Named("u1")), Artist: strings.Repeat("歌", 90), Album: strings.Repeat("集", 90), Title: strings.Repeat("曲", 90)},
	}
}

func TestBuild_SegmentsFitFilesystemLimit(t *testing.T) {
	builders := map[string]func(core.AudioRefParts, string) core.AudioRef{"canonical": core.NewAudioRef, "legacy": core.LegacyAudioRef}
	for name, track := range longTracks() {
		for builder, build := range builders {
			ref := build(track, "/tmp/x.mp3")
			for _, r := range []core.AudioRef{ref, core.StagedReplace(ref, testAttemptID)} {
				requireFilesystemSafe(t, name+"/"+builder, string(r))
			}
		}
	}
}

func requireFilesystemSafe(t *testing.T, label, ref string) {
	t.Helper()
	if !utf8.ValidString(ref) {
		t.Fatalf("%s: invalid UTF-8 in %q", label, ref)
	}
	for _, seg := range strings.Split(ref, "/") {
		if len(seg) > 255 {
			t.Fatalf("%s: segment of %d bytes", label, len(seg))
		}
	}
}

func TestBuild_LongNamesStoreOnFilesystem(t *testing.T) {
	for name, track := range longTracks() {
		src := filepath.Join(t.TempDir(), "in.mp3")
		if err := os.WriteFile(src, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		dest := filepath.Join(t.TempDir(), string(core.StagedReplace(core.NewAudioRef(track, src), testAttemptID)))
		if err := os.MkdirAll(filepath.Dir(dest), 0o750); err != nil {
			t.Fatalf("%s: mkdir failed: %v", name, err)
		}
		if err := os.WriteFile(dest, []byte("x"), 0o600); err != nil {
			t.Fatalf("%s: write failed: %v", name, err)
		}
	}
}

func TestBuild_ShortNamesUnchanged(t *testing.T) {
	track := core.AudioRefParts{UserID: ids.NewUserId(idstest.Named("u1")), Artist: "Björk", Album: "", Title: "Army of Me"}
	if got, want := core.LegacyAudioRef(track, "x.flac"), core.AudioRef(idstest.Named("u1").String()+"/Björk/Unknown Album/Army of Me.flac"); got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestBuild_StripsControlBytesAndInvalidUTF8(t *testing.T) {
	track := core.AudioRefParts{UserID: ids.NewUserId(idstest.Named("u1")), Artist: "Bad\x01Artist", Album: "Album", Title: "Title\xffBytes"}
	ref := core.LegacyAudioRef(track, "x.mp3")

	if !utf8.ValidString(string(ref)) {
		t.Fatalf("ref is not valid UTF-8: %q", ref)
	}
	for _, r := range ref {
		if unicode.IsControl(r) {
			t.Fatalf("ref %q retains control character %U", ref, r)
		}
	}
}

func TestBuildLegacy_DropsAControlCharDeterministically(t *testing.T) {
	const input = "Ab\x01c"
	const want = "Abc"

	if got := legacySegment(input); got != want {
		t.Fatalf("the legacy segment of %q = %q, want %q", input, got, want)
	}
	if got := legacySegment(input); got != want {
		t.Fatalf("the legacy segment of %q not deterministic, got %q, want %q", input, got, want)
	}
}

func TestBuild_LongNamesDifferingInTailDoNotCollide(t *testing.T) {
	base := strings.Repeat("x", 200)
	mk := func(tail string) string {
		return string(core.NewAudioRef(core.AudioRefParts{UserID: ids.NewUserId(idstest.Named("u1")), Artist: "a", Album: "b", Title: base + tail}, "x.mp3"))
	}
	if mk("1") == mk("2") {
		t.Fatal("distinct long titles collided")
	}
	first, again := mk("1"), mk("1")
	if first != again {
		t.Fatal("ref is not deterministic")
	}
}

func TestNewAudioRef_NamesTheUserArtistAlbumAndTitleInSafeLowerCase(t *testing.T) {
	tests := []struct {
		name  string
		track core.AudioRefParts
		want  string
	}{
		{
			name: "normal track",
			track: core.AudioRefParts{
				UserID: ids.NewUserId(idstest.Named("uid")),
				Artist: "The Weeknd",
				Album:  "After Hours",
				Title:  "Blinding Lights",
			},
			want: idstest.Named("uid").String() + "/the weeknd/after hours/blinding lights.mp3",
		},
		{
			name: "empty album defaults to Unknown Album",
			track: core.AudioRefParts{
				UserID: ids.NewUserId(idstest.Named("uid")),
				Artist: "Artist",
				Album:  "",
				Title:  "Song",
			},
			want: idstest.Named("uid").String() + "/artist/unknown album/song.mp3",
		},
		{
			name: "forbidden chars stripped and case/unicode normalized",
			track: core.AudioRefParts{
				UserID: ids.NewUserId(idstest.Named("uid")),
				Artist: "AC/DC",
				Album:  `The "Best" Album`,
				Title:  "Song: Title?",
			},
			want: idstest.Named("uid").String() + "/ac dc/the best album/song title.mp3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := core.NewAudioRef(tt.track, "/tmp/acquire/downloaded.mp3")
			if string(got) != tt.want {
				t.Errorf("Build() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildLegacy_SanitizesEachSegment(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "empty string", input: "", want: "Unknown"},
		{name: "all forbidden chars", input: `<>:"/\|?*;`, want: "Unknown"},
		{name: "normal string", input: "Hello World", want: "Hello World"},
		{name: "mixed content", input: `Song: "Title"`, want: "Song Title"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := legacySegment(tt.input)
			if got != tt.want {
				t.Errorf("the legacy segment of %q = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestTrackScoped_PutsTheTrackIDBeforeTheExtension(t *testing.T) {
	id := ids.NewTrackId()
	got := core.TrackScoped("u/a/b/song.opus", id)
	if want := core.AudioRef("u/a/b/song." + id.String() + ".opus"); got != want {
		t.Errorf("TrackScoped = %q, want %q", got, want)
	}
}

func TestTrackScoped_IgnoresDotsInTheDirectories(t *testing.T) {
	id := ids.NewTrackId()
	got := core.TrackScoped("staging.v2/u/mr. big/x/to be with you.opus", id)
	if want := core.AudioRef("staging.v2/u/mr. big/x/to be with you." + id.String() + ".opus"); got != want {
		t.Errorf("TrackScoped = %q, want %q", got, want)
	}
}

func legacyTitle(title string) string {
	ref := core.LegacyAudioRef(core.AudioRefParts{UserID: ids.NewUserId(idstest.Named("u")), Artist: "a", Album: "b", Title: title}, "x.mp3")
	return strings.TrimSuffix(strings.Split(string(ref), "/")[3], ".mp3")
}

func TestBuildLegacy_ASegmentOfExactlyTheCapIsKeptWhole(t *testing.T) {
	title := strings.Repeat("t", 120)
	if got := legacyTitle(title); got != title {
		t.Errorf("segment = %q, want the 120-byte title unchanged", got)
	}
}

func TestBuildLegacy_ASegmentOverTheCapKeepsItsHeadAndEndsInAHash(t *testing.T) {
	title := strings.Repeat("t", 121)

	got := legacyTitle(title)

	if len(got) != 120 {
		t.Fatalf("segment = %q (%d bytes), want exactly 120", got, len(got))
	}
	head, hash, ok := strings.Cut(got, "-")
	if !ok || head != title[:111] || len(hash) != 8 || strings.Trim(hash, "0123456789abcdef") != "" {
		t.Errorf("segment = %q, want the first 111 bytes, a dash and 8 hex digits", got)
	}
}

func TestBuildLegacy_ACapThatFallsInsideACharacterCutsBeforeIt(t *testing.T) {
	title := "a" + strings.Repeat("歌", 60)

	got := legacyTitle(title)

	head, _, ok := strings.Cut(got, "-")
	if !ok || head != title[:109] {
		t.Errorf("segment = %q, want the 109 bytes before the character the cap splits", got)
	}
}
