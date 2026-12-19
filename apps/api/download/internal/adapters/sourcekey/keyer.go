package sourcekey

import (
	"altune/api/download/internal/adapters/youtube"
	"altune/api/download/internal/ports"
	"net/url"
	"strings"
)

type Keyer struct{}

var _ ports.SourceKeyer = Keyer{}

func (Keyer) SourceKey(rawURL string) string { return Of(rawURL) }

func Of(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Hostname() == "" {
		return hostlessKey(rawURL)
	}
	host := strings.ToLower(u.Hostname())
	if !youtube.IsHost(host) {
		return otherHostKey(host, u)
	}
	if id := youtube.VideoIDIn(u); id != "" {
		return "youtube:" + string(id)
	}
	return ""
}

var pathIdentifiedHosts = map[string]bool{
	"soundcloud.com":     true,
	"api.soundcloud.com": true,
}

func otherHostKey(host string, u *url.URL) string {
	host = strings.TrimPrefix(strings.TrimPrefix(host, "www."), "m.")
	path := strings.TrimSuffix(u.EscapedPath(), "/")
	if pathIdentifiedHosts[host] {
		return strings.ToLower(host + path)
	}
	if query := u.Query().Encode(); query != "" {
		return host + path + "?" + query
	}
	return host + path
}

func hostlessKey(rawURL string) string {
	key := strings.ToLower(strings.TrimSpace(rawURL))
	key = strings.TrimPrefix(strings.TrimPrefix(key, "www."), "m.")
	return strings.TrimSuffix(key, "/")
}
