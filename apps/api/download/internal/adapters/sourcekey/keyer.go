package sourcekey

import (
	"altune/api/download/internal/adapters/youtube"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"net/url"
	"strings"
)

type Keyer struct{}

var _ ports.SourceKeyer = Keyer{}

func (Keyer) SourceKey(rawURL string) core.SourceKey { return Of(rawURL) }

func Of(rawURL string) core.SourceKey {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Hostname() == "" {
		return hostlessKey(rawURL)
	}
	host := strings.ToLower(u.Hostname())
	if !youtube.IsHost(host) {
		return otherHostKey(host, u)
	}
	if id := youtube.VideoIDIn(u); id != "" {
		return core.SourceKey("youtube:" + string(id))
	}
	return ""
}

var pathIdentifiedHosts = map[string]bool{
	"soundcloud.com":     true,
	"api.soundcloud.com": true,
}

func otherHostKey(host string, u *url.URL) core.SourceKey {
	host = strings.TrimPrefix(strings.TrimPrefix(host, "www."), "m.")
	path := strings.TrimSuffix(u.EscapedPath(), "/")
	if pathIdentifiedHosts[host] {
		return core.SourceKey(strings.ToLower(host + path))
	}
	if query := u.Query().Encode(); query != "" {
		return core.SourceKey(host + path + "?" + query)
	}
	return core.SourceKey(host + path)
}

func hostlessKey(rawURL string) core.SourceKey {
	key := strings.ToLower(strings.TrimSpace(rawURL))
	key = strings.TrimPrefix(strings.TrimPrefix(key, "www."), "m.")
	return core.SourceKey(strings.TrimSuffix(key, "/"))
}
