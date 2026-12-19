package core_test

import (
	"altune/api/download/internal/core"
	"testing"
)

func TestAcquisitionVerification_ToolsPresentNeedsEveryTool(t *testing.T) {
	all := core.Verification{Ffprobe: true, Ffmpeg: true, Fpcalc: true, Downloader: true}
	if !all.ToolsPresent() {
		t.Fatalf("%+v.ToolsPresent() = false, want true with every tool present", all)
	}
	missing := map[string]func(*core.Verification){
		"ffprobe": func(v *core.Verification) { v.Ffprobe = false },
		"ffmpeg":  func(v *core.Verification) { v.Ffmpeg = false },
		"fpcalc":  func(v *core.Verification) { v.Fpcalc = false },
		"yt-dlp":  func(v *core.Verification) { v.Downloader = false },
	}
	for tool, drop := range missing {
		v := all
		drop(&v)
		if v.ToolsPresent() {
			t.Errorf("without %s: ToolsPresent() = true, want false", tool)
		}
	}
}
