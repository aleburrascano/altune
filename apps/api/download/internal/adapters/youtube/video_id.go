package youtube

import (
	"altune/api/download/internal/core"
	"net/url"
	"regexp"
	"strings"
)

const Provider core.RecordingProvider = "youtube"

type VideoID string

const (
	shortHost           = "youtu.be"
	musicWatchURLPrefix = "https://music.youtube.com/watch?v="
)

var hosts = map[string]bool{
	"youtube.com":       true,
	"www.youtube.com":   true,
	"m.youtube.com":     true,
	"music.youtube.com": true,
	shortHost:           true,

	"youtube-nocookie.com":     true,
	"www.youtube-nocookie.com": true,
}

var videoIDPathPrefixes = map[string]bool{"embed": true, "v": true, "shorts": true, "live": true}

var videoIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

func (id VideoID) IsValid() bool { return videoIDPattern.MatchString(string(id)) }

func (id VideoID) MusicWatchURL() string { return musicWatchURLPrefix + string(id) }

func IsHost(host string) bool { return hosts[host] }

func VideoIDIn(u *url.URL) VideoID {
	segments := strings.Split(strings.Trim(u.Path, "/"), "/")
	switch {
	case strings.ToLower(u.Hostname()) == shortHost:
		return validOrNone(segments[0])
	case len(segments) == 1 && segments[0] == "watch":
		return validOrNone(u.Query().Get("v"))
	case len(segments) == 2 && videoIDPathPrefixes[segments[0]]:
		return validOrNone(segments[1])
	}
	return ""
}

func validOrNone(text string) VideoID {
	if id := VideoID(text); id.IsValid() {
		return id
	}
	return ""
}
