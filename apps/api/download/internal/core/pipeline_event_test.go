package core_test

import (
	"altune/api/download/internal/core"
	"altune/api/shared/ids"
	"testing"
)

func TestGradeWire_EveryGradeOfTheListHasItsWord(t *testing.T) {
	want := map[core.Grade]string{core.GradeA: "A", core.GradeAUser: "A", core.GradeB: "B", core.GradeC: "C", core.GradeD: "D", core.GradeF: "F"}
	for grade, word := range want {
		if got, ok := core.GradeWire(grade); !ok || got != word {
			t.Errorf("GradeWire(%q) = %q, %v, want %q", grade, got, ok, word)
		}
	}
	for _, grade := range []core.Grade{core.BestAvailable, "Z"} {
		if got, ok := core.GradeWire(grade); ok || got != "" {
			t.Errorf("GradeWire(%q) = %q, %v, want no word", grade, got, ok)
		}
	}
}

func TestSourceKindWire_SaysArtTrackUploadOrOther(t *testing.T) {
	for kind, want := range map[core.SourceKind]string{
		core.OfficialAudio: "official_art_track", core.LabelUpload: "upload", core.FanUpload: "upload",
		core.UserUpload: "upload", core.OfficialVideo: "other", "": "other",
	} {
		if got := core.SourceKindWire(kind); got != want {
			t.Errorf("SourceKindWire(%q) = %q, want %q", kind, got, want)
		}
	}
}

func TestCodecWire_NamesTheCodecFamilyWhateverItsCaseOrProfile(t *testing.T) {
	for codec, want := range map[string]string{
		"mp4a.40.2": "aac", "AAC": "aac", "opus": "opus", "Vorbis": "vorbis", "mp3": "mp3", "mp3float": "mp3", "flac": "other", "": "other",
	} {
		if got := core.CodecWire(codec); got != want {
			t.Errorf("CodecWire(%q) = %q, want %q", codec, got, want)
		}
	}
}

func TestTitleLabelWire_NamesTheFirstLabel(t *testing.T) {
	for _, tt := range []struct {
		labels []string
		want   string
	}{
		{nil, "none"},
		{[]string{"live", "cover"}, "live"},
		{[]string{"cover"}, "cover"},
		{[]string{"karaoke"}, "karaoke"},
		{[]string{"remix"}, "remix"},
		{[]string{"slowed", "reverb"}, "slowed"},
		{[]string{"sped up"}, "sped_up"},
		{[]string{"reverb"}, "other"},
	} {
		if got := core.TitleLabelWire(tt.labels); got != tt.want {
			t.Errorf("TitleLabelWire(%q) = %q, want %q", tt.labels, got, tt.want)
		}
	}
}

func TestUpgradeJourney_OneTrackKeepsOneJourney(t *testing.T) {
	track, err := ids.ParseTrackId("0b0f2c1e-5a3d-4c8e-9a51-6f1f3f0a7c11")
	if err != nil {
		t.Fatal(err)
	}

	if got, want := core.UpgradeJourney(track).String(), "13e7a817-2a13-5f70-82b0-a1bcdf9a1790"; got != want {
		t.Errorf("UpgradeJourney = %q, want %q: stored events are joined on it", got, want)
	}
	if core.UpgradeJourney(track) == core.UpgradeJourney(ids.NewTrackId()) {
		t.Error("two tracks share a journey")
	}
}
