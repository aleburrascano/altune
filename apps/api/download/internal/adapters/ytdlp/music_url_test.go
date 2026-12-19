package ytdlp_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/ytdlp"
	"context"
	"strings"
	"testing"
)

func TestDownload_SendsYouTubeWatchLinksThroughYouTubeMusic(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"https://www.youtube.com/watch?v=XDC3uH1FSgw":                "https://music.youtube.com/watch?v=XDC3uH1FSgw",
		"https://youtube.com/watch?v=XDC3uH1FSgw":                    "https://music.youtube.com/watch?v=XDC3uH1FSgw",
		"https://m.youtube.com/watch?v=XDC3uH1FSgw":                  "https://music.youtube.com/watch?v=XDC3uH1FSgw",
		"https://youtu.be/XDC3uH1FSgw":                               "https://music.youtube.com/watch?v=XDC3uH1FSgw",
		"https://www.youtube.com/watch?v=XDC3uH1FSgw&list=RDXDC&t=4": "https://music.youtube.com/watch?v=XDC3uH1FSgw",
		"https://music.youtube.com/watch?v=XDC3uH1FSgw":              "https://music.youtube.com/watch?v=XDC3uH1FSgw",
		"https://soundcloud.com/prettifun/rollacoasta":               "https://soundcloud.com/prettifun/rollacoasta",
		"https://www.youtube.com/playlist?list=PL123":                "https://www.youtube.com/playlist?list=PL123",
		"https://www.youtube.com/watch?v=short":                      "https://www.youtube.com/watch?v=short",
		"https://notyoutube.com/watch?v=XDC3uH1FSgw":                 "https://notyoutube.com/watch?v=XDC3uH1FSgw",
	}
	for in, want := range cases {
		t.Run(in, func(t *testing.T) {
			argv := downloadArgv(t, ytdlp.MustNewClient(ytdlp.ClientSettings{Binary: fakeYtDlp(t)}, downloadtest.FixedNow, downloadtest.InstantSleep), in)
			if got := argv[len(argv)-1]; got != want {
				t.Errorf("Download(%q) fetched %q, want %q", in, got, want)
			}
		})
	}
}

func TestClient_DownloadPreviewAndCanaryFetchYouTubeThroughYouTubeMusic(t *testing.T) {
	t.Parallel()
	for name, caller := range map[string]ytDlpCaller{
		"download": {"-x", func(ctx context.Context, s *ytdlp.Client, outDir string) {
			_, _ = s.Download(ctx, "https://www.youtube.com/watch?v=XDC3uH1FSgw", outDir)
		}},
		"preview": {"-x", func(ctx context.Context, s *ytdlp.Client, outDir string) {
			_, _ = s.DownloadPreview(ctx, "https://youtu.be/XDC3uH1FSgw", outDir, 30)
		}},
		"canary": ytDlpCallers["canary"],
	} {
		t.Run(name, func(t *testing.T) {
			argv := recordedArgv(t, ytdlp.MustNewClient(ytdlp.ClientSettings{Binary: fakeYtDlp(t)}, downloadtest.FixedNow, downloadtest.InstantSleep), caller)
			last := argv[len(argv)-1]
			if !strings.HasPrefix(last, "https://music.youtube.com/watch?v=") {
				t.Fatalf("yt-dlp got %q, want a music.youtube.com watch URL", last)
			}
		})
	}
}
