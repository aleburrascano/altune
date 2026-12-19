package ytdlp

import (
	"altune/api/download/internal/adapters/youtube"
	"net/url"
	"strings"
)

var youTubeWatchHosts = map[string]bool{
	"www.youtube.com": true,
	"youtube.com":     true,
	"m.youtube.com":   true,
}

func ytDlpURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	id := youTubeWatchID(parsed)
	if !id.IsValid() {
		return raw
	}
	return id.MusicWatchURL()
}

func youTubeWatchID(u *url.URL) youtube.VideoID {
	host := strings.ToLower(u.Host)
	switch {
	case host == "youtu.be":
		return youtube.VideoID(strings.TrimPrefix(u.Path, "/"))
	case youTubeWatchHosts[host] && u.Path == "/watch":
		return youtube.VideoID(u.Query().Get("v"))
	}
	return ""
}
