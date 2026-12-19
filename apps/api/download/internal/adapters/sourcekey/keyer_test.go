package sourcekey_test

import (
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/adapters/youtube"
	"altune/api/download/internal/core"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func TestOf_KeysTheMusicWatchURLAsTheVideo(t *testing.T) {
	const id = "dQw4w9WgXcQ"
	url := youtube.VideoID(id).MusicWatchURL()
	if url != "https://music.youtube.com/watch?v="+id {
		t.Fatalf("watch URL for %q = %q", id, url)
	}
	if got := sourcekey.Of(url); got != "youtube:"+id {
		t.Fatalf("Of(%q) = %q, want %q", url, got, "youtube:"+id)
	}
}

func TestOf_CollapsesTheSameYouTubeVideo(t *testing.T) {
	same := []string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		"https://music.youtube.com/watch?v=dQw4w9WgXcQ",
		"https://m.youtube.com/watch?v=dQw4w9WgXcQ",
		"https://youtube.com/watch?v=dQw4w9WgXcQ&list=RDabc",
		"https://youtu.be/dQw4w9WgXcQ?si=xyz",
		"https://www.youtube.com/embed/dQw4w9WgXcQ",
		"https://www.youtube.com:443/watch?v=dQw4w9WgXcQ",
	}

	want := core.SourceKey("youtube:dQw4w9WgXcQ")
	for _, raw := range same {
		if got := sourcekey.Of(raw); got != want {
			t.Errorf("sourcekey.Of(%q) = %q, want %q — the same video under two spellings must exclude as one", raw, got, want)
		}
	}
}

func TestOf_DistinguishesDifferentVideos(t *testing.T) {
	a := sourcekey.Of("https://www.youtube.com/watch?v=dQw4w9WgXcQ")
	b := sourcekey.Of("https://www.youtube.com/watch?v=aaaaaaaaaaa")
	if a == b {
		t.Errorf("distinct videos collapsed to %q", a)
	}
}

func TestOf_RefusesAVideoIDFromALookalikeHost(t *testing.T) {
	imposters := []string{
		"https://notyoutube.com/watch?v=aaaaaaaaaaa",
		"https://evilyoutube.com/watch?v=aaaaaaaaaaa",
		"https://x.test/?u=youtube.com/watch?v=aaaaaaaaaaa",
		"https://www.youtube.com@evil.test/watch?v=aaaaaaaaaaa",
	}

	for _, raw := range imposters {
		got := sourcekey.Of(raw)
		if strings.HasPrefix(string(got), "youtube:") {
			t.Errorf("sourcekey.Of(%q) = %q, want a key of its own — a lookalike host must not take a video's identity", raw, got)
		}
	}
}

func TestOf_NormalizesNonYouTubeURLs(t *testing.T) {
	tests := []struct{ in, want string }{
		{"https://soundcloud.com/artist/song", "soundcloud.com/artist/song"},
		{"http://www.soundcloud.com/artist/song/", "soundcloud.com/artist/song"},
		{"https://soundcloud.com/Artist/Song?in=x", "soundcloud.com/artist/song"},
		{"yt:master", "yt:master"},
	}
	for _, tt := range tests {
		if got := sourcekey.Of(tt.in); string(got) != tt.want {
			t.Errorf("sourcekey.Of(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestOf_CollapsesEveryURLSpellingOfOneUpload(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want string
	}{
		{"youtube", []string{
			"https://www.youtube.com/watch?v=dQw4w9WgXcQ",
			"https://www.youtube.com/shorts/dQw4w9WgXcQ",
			"https://youtube.com/live/dQw4w9WgXcQ?feature=share",
			"https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ",
			"https://youtube-nocookie.com/embed/dQw4w9WgXcQ",
		}, "youtube:dQw4w9WgXcQ"},
		{"soundcloud", []string{
			"https://soundcloud.com/artist/song",
			"https://m.soundcloud.com/artist/song",
			"https://www.soundcloud.com/artist/song/",
		}, "soundcloud.com/artist/song"},
	}
	for _, tt := range tests {
		for _, raw := range tt.in {
			if got := sourcekey.Of(raw); string(got) != tt.want {
				t.Errorf("%s: sourcekey.Of(%q) = %q, want %q", tt.name, raw, got, tt.want)
			}
		}
	}
}

func TestOf_CollapsesEverySpellingOfOneYouTubeVideo(t *testing.T) {
	same := []string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		"https://www.youtube.com:443/watch?v=dQw4w9WgXcQ",
		"https://m.youtube.com/watch?v=dQw4w9WgXcQ",
		"https://www.youtube.com/embed/dQw4w9WgXcQ",
		"https://WWW.YOUTUBE.COM/watch?v=dQw4w9WgXcQ",
		"https://WWW.YOUTUBE.COM/shorts/dQw4w9WgXcQ",
		"http://www.youtube.com/shorts/dQw4w9WgXcQ",
		"https://www.youtube.com/shorts/dQw4w9WgXcQ/",
		"https://www.youtube.com/shorts/dQw4w9WgXcQ?si=abc123",
		"https://www.youtube.com/shorts/dQw4w9WgXcQ#comments",
		"https://m.youtube.com/shorts/dQw4w9WgXcQ?feature=share",
		"https://youtube.com/shorts/dQw4w9WgXcQ?si=abc&t=10",
		"https://www.youtube.com/live/dQw4w9WgXcQ",
		"https://www.youtube.com/live/dQw4w9WgXcQ?si=abc&t=120",
		"https://www.youtube.com/live/dQw4w9WgXcQ/",
		"https://youtu.be/dQw4w9WgXcQ?t=42&si=xyz",
		"https://youtu.be/dQw4w9WgXcQ#t=42",
		"https://music.youtube.com/watch?v=dQw4w9WgXcQ&list=RDAMVM&si=x",
		"https://www.youtube.com/watch?list=PLabc&v=dQw4w9WgXcQ&t=5",
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ#t=30",
		"https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ?start=10&rel=0",
		"https://WWW.YOUTUBE-NOCOOKIE.COM/embed/dQw4w9WgXcQ",
		"https://www.youtube-nocookie.com:443/embed/dQw4w9WgXcQ",
		"http://youtube-nocookie.com/embed/dQw4w9WgXcQ#x",
	}

	want := core.SourceKey("youtube:dQw4w9WgXcQ")
	for _, raw := range same {
		if got := sourcekey.Of(raw); got != want {
			t.Errorf("sourcekey.Of(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestOf_KeepsDifferentVideosApartInEverySpelling(t *testing.T) {
	pairs := [][2]string{
		{"https://www.youtube.com/watch?v=dQw4w9WgXcQ", "https://www.youtube.com/watch?v=aaaaaaaaaaa"},
		{"https://www.youtube.com/shorts/dQw4w9WgXcQ", "https://www.youtube.com/shorts/aaaaaaaaaaa"},
		{"https://www.youtube.com/live/dQw4w9WgXcQ", "https://www.youtube.com/live/aaaaaaaaaaa"},
		{"https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ", "https://www.youtube-nocookie.com/embed/aaaaaaaaaaa"},
		{"https://www.youtube.com/shorts/dQw4w9WgXcQ", "https://www.youtube.com/shorts/DQW4W9WGXCQ"},
		{"https://m.soundcloud.com/artist/song", "https://m.soundcloud.com/artist/other"},
		{"https://m.soundcloud.com/artist/sets/song", "https://soundcloud.com/artist/song"},
	}
	for _, p := range pairs {
		if a, b := sourcekey.Of(p[0]), sourcekey.Of(p[1]); a == b {
			t.Errorf("sourcekey.Of(%q) and sourcekey.Of(%q) both = %q, want distinct keys", p[0], p[1], a)
		}
	}
}

func TestOf_RefusesAVideoIDFromALookalikeHostOrPath(t *testing.T) {
	imposters := []string{
		"https://notyoutube.com/watch?v=aaaaaaaaaaa",
		"https://x.test/?u=youtube.com/watch?v=aaaaaaaaaaa",
		"https://www.youtube.com@evil.test/watch?v=aaaaaaaaaaa",
		"https://youtube.com.evil.com/shorts/dQw4w9WgXcQ",
		"https://www.youtube.com.evil.com/live/dQw4w9WgXcQ",
		"https://evilyoutube.com/shorts/dQw4w9WgXcQ",
		"https://notyoutube-nocookie.com/embed/dQw4w9WgXcQ",
		"https://youtube-nocookie.com.evil.com/embed/dQw4w9WgXcQ",
		"https://www.youtube-nocookie.evil.com/embed/dQw4w9WgXcQ",
		"https://youtu.be.evil.com/dQw4w9WgXcQ",
		"https://m.youtube.com.evil.com/shorts/dQw4w9WgXcQ",
		"https://music.youtube.com.evil.com/watch?v=dQw4w9WgXcQ",
		"https://www.youtube.com@evil.test/shorts/dQw4w9WgXcQ",
		"https://www.youtube-nocookie.com@evil.test/embed/dQw4w9WgXcQ",
		"https://evil.test/www.youtube.com/shorts/dQw4w9WgXcQ",
		"https://evil.test/shorts/dQw4w9WgXcQ",
		"https://evil.test/embed/dQw4w9WgXcQ?u=https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ",
		"https://xn--youtube-ix0d.com/shorts/dQw4w9WgXcQ",
		"https://yоutube.com/shorts/dQw4w9WgXcQ",
		"https://www.youtube.com.:443@evil.test/live/dQw4w9WgXcQ",
	}
	for _, raw := range imposters {
		if got := sourcekey.Of(raw); strings.HasPrefix(string(got), "youtube:") {
			t.Errorf("sourcekey.Of(%q) = %q, want a key that is not a YouTube video key", raw, got)
		}
	}
}

func TestOf_KeepsALookalikeSoundCloudHostOffTheSoundCloudKey(t *testing.T) {
	want := core.SourceKey("soundcloud.com/artist/song")
	imposters := []string{
		"https://m.soundcloud.com.attacker.net/artist/song",
		"https://soundcloud.com.attacker.net/artist/song",
		"https://evilsoundcloud.com/artist/song",
		"https://m.evilsoundcloud.com/artist/song",
		"https://m.soundcloud.com@attacker.net/artist/song",
		"https://attacker.net/soundcloud.com/artist/song",
		"https://attacker.net/m.soundcloud.com/artist/song",
		"https://sоundcloud.com/artist/song",
	}
	for _, raw := range imposters {
		got := sourcekey.Of(raw)
		if got == want || strings.HasPrefix(string(got), "soundcloud.com/") {
			t.Errorf("sourcekey.Of(%q) = %q, want a key that is not a soundcloud.com key", raw, got)
		}
	}
}

func TestOf_CollapsesEverySpellingOfOneSoundCloudUpload(t *testing.T) {
	tests := []struct {
		in   []string
		want string
	}{
		{[]string{
			"https://soundcloud.com/artist/song",
			"https://www.soundcloud.com/artist/song/",
			"https://M.SOUNDCLOUD.COM/Artist/Song",
			"https://m.soundcloud.com/Artist/Song",
			"https://m.soundcloud.com/artist/song/",
			"http://m.soundcloud.com/artist/song",
			"https://m.soundcloud.com/artist/song?si=abc&utm_source=clipboard",
			"https://SoundCloud.com/ARTIST/SONG",
		}, "soundcloud.com/artist/song"},
		{[]string{
			"https://soundcloud.com/artist/sets/album",
			"https://m.soundcloud.com/artist/sets/album",
			"https://M.SoundCloud.com/Artist/Sets/Album/",
			"https://www.soundcloud.com/artist/sets/album?si=x",
		}, "soundcloud.com/artist/sets/album"},
	}
	for _, tt := range tests {
		for _, raw := range tt.in {
			if got := sourcekey.Of(raw); string(got) != tt.want {
				t.Errorf("sourcekey.Of(%q) = %q, want %q", raw, got, tt.want)
			}
		}
	}
}

func TestOf_GivesNoSharedYouTubeKeyToEmptyOrMalformedInput(t *testing.T) {
	inputs := []string{
		"",
		"   ",
		"not a url",
		"://",
		"https://",
		"https:///shorts/dQw4w9WgXcQ",
		"https://www.youtube.com/shorts/",
		"https://www.youtube.com/shorts",
		"https://www.youtube.com/live/",
		"https://www.youtube.com/live",
		"https://www.youtube-nocookie.com/embed/",
		"https://www.youtube-nocookie.com/",
		"https://youtu.be/",
		"https://www.youtube.com/@artist/live",
		"https://www.youtube.com/shorts/%00%00",
	}
	for _, raw := range inputs {
		if got := sourcekey.Of(raw); got == "youtube:" || got == "youtube:live" || got == "youtube:shorts" || got == "youtube:embed" {
			t.Errorf("sourcekey.Of(%q) = %q, want no YouTube key without a video id", raw, got)
		}
	}
	if got := sourcekey.Of(""); got != "" {
		t.Errorf("sourcekey.Of(\"\") = %q, want empty", got)
	}
}

func TestOf_RejectsAYouTubeURLWhoseVideoIDIsNotValid(t *testing.T) {
	inputs := []string{
		"https://www.youtube.com/watch?v=short",
		"https://music.youtube.com/watch?v=aaaaaaaaaaaa",
		"https://music.youtube.com/watch?v=aaaaaaaaaa!",
		"https://youtu.be/short",
		"https://www.youtube.com/shorts/short",
		"https://www.youtube.com/playlist?list=PLaaaaaaaaaaa",
		"https://www.youtube.com/watch",
	}
	for _, raw := range inputs {
		if got := sourcekey.Of(raw); got != "" {
			t.Errorf("sourcekey.Of(%q) = %q, want no key: a YouTube URL without a valid video id is not a candidate", raw, got)
		}
	}
}

func TestOf_KeepsTwoDifferentItemsOnAQueryIdentifiedHostApart(t *testing.T) {
	first := sourcekey.Of("https://media.example.org/play?item=4821&utm_source=a")
	second := sourcekey.Of("https://media.example.org/play?item=9034&utm_source=a")

	if first == "" || first == second {
		t.Errorf("keys = %q and %q, want two distinct keys for two different items", first, second)
	}
}

func TestOf_KeepsTwoSchemelessItemsApartByTheirQuery(t *testing.T) {
	first := sourcekey.Of("youtube.com/watch?v=album")
	second := sourcekey.Of("youtube.com/watch?v=single")

	if first == "" || first == second {
		t.Errorf("keys = %q and %q, want two distinct keys even without a scheme", first, second)
	}
}

func TestOf_TreatsTheSameQueryInAnyOrderAsOneItem(t *testing.T) {
	a := sourcekey.Of("https://media.example.org/play?item=4821&disc=2")
	b := sourcekey.Of("https://MEDIA.example.org/play/?disc=2&item=4821")

	if a != b {
		t.Errorf("keys = %q and %q, want one key for one item", a, b)
	}
}

func TestOf_CollapsesAnUppercaseMobileSoundCloudHost(t *testing.T) {
	tests := []struct{ in, want string }{
		{"https://M.SOUNDCLOUD.COM/Artist/Song", "soundcloud.com/artist/song"},
		{"https://M.SoundCloud.com/Artist/Sets/Album/", "soundcloud.com/artist/sets/album"},
	}
	for _, tt := range tests {
		if got := sourcekey.Of(tt.in); string(got) != tt.want {
			t.Errorf("sourcekey.Of(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestOf_EveryYouTubeFormOfAVideoGivesOneKey(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		id := rapid.StringMatching(`[A-Za-z0-9_-]{11}`).Draw(t, "id")
		want := core.SourceKey("youtube:" + id)
		for _, form := range []string{
			"https://www.youtube.com/watch?v=" + id,
			"https://youtu.be/" + id,
			"https://m.youtube.com/embed/" + id,
			"https://music.youtube.com/watch?v=" + id + "&list=PL1",
			"  https://youtube.com/shorts/" + id + "  ",
		} {
			if got := sourcekey.Of(form); got != want {
				t.Fatalf("Of(%q) = %q, want %q", form, got, want)
			}
		}
	})
}

func TestOf_IgnoresPaddingTrailingSlashAndHostCase(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		host := rapid.StringMatching(`[a-z]{3,10}\.(com|net|org)`).Filter(func(h string) bool {
			return !strings.Contains(h, "youtu")
		}).Draw(t, "host")
		path := rapid.StringMatching(`(/[a-z0-9]{1,8}){0,3}`).Draw(t, "path")
		base := "https://" + host + path

		want := sourcekey.Of(base)

		for _, variant := range []string{" " + base + " ", "https://" + strings.ToUpper(host) + path + "/", "HTTPS://" + host + path} {
			if got := sourcekey.Of(variant); got != want {
				t.Fatalf("Of(%q) = %q, want %q (the key of %q)", variant, got, want, base)
			}
		}
	})
}
