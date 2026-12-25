package core

import "maps"

type HostLimit struct {
	PerSecond    float64
	Burst        int
	BoundedQueue bool
}

const (
	defaultBurst = 4

	statusForbidden          = 403
	statusTooManyRequests    = 429
	statusServiceUnavailable = 503
)

var hostLimits = map[string]HostLimit{
	"musicbrainz.org":            {PerSecond: 1, Burst: 1, BoundedQueue: true},
	"itunes.apple.com":           {PerSecond: 0.25, Burst: defaultBurst, BoundedQueue: true},
	"music.youtube.com":          {PerSecond: 2, Burst: defaultBurst},
	"api.discogs.com":            {PerSecond: 1, Burst: 1, BoundedQueue: true},
	"api.deezer.com":             {PerSecond: 5, Burst: defaultBurst},
	"api-v2.soundcloud.com":      {PerSecond: 3, Burst: defaultBurst},
	"na.web.skill.music.a2z.com": {PerSecond: 2, Burst: defaultBurst},
	"api-partner.spotify.com":    {PerSecond: 3, Burst: defaultBurst},
	"api.genius.com":             {PerSecond: 2, Burst: defaultBurst},
	"sheets.googleapis.com":      {PerSecond: 2, Burst: defaultBurst},
	"webservice.fanart.tv":       {PerSecond: 2, Burst: defaultBurst},
	"coverartarchive.org":        {PerSecond: 2, Burst: defaultBurst},
	"api.music.apple.com":        {PerSecond: 3, Burst: defaultBurst},
	"open.spotify.com":           {PerSecond: 3, Burst: defaultBurst},
	"auth.deezer.com":            {PerSecond: 1, Burst: defaultBurst},
	"pipe.deezer.com":            {PerSecond: 3, Burst: defaultBurst},
	"theaudiodb.com":             {PerSecond: 0.5, Burst: defaultBurst},
	"music.amazon.com":           {PerSecond: 2, Burst: defaultBurst},
	"music.apple.com":            {PerSecond: 2, Burst: defaultBurst},
	"clienttoken.spotify.com":    {PerSecond: 2, Burst: defaultBurst},
	"soundcloud.com":             {PerSecond: 2, Burst: defaultBurst},
	"imgur.gg":                   {PerSecond: 2, Burst: defaultBurst},
	"krakenfiles.com":            {PerSecond: 2, Burst: defaultBurst},
	"api.acoustid.org":           {PerSecond: 3, Burst: 3},
	"cdnt-preview.dzcdn.net":     {PerSecond: 1, Burst: 1},
	"www.youtube.com":            {PerSecond: 5, Burst: 1},
	"api.listenbrainz.org":       {PerSecond: 1, Burst: 1},
	"www.wikidata.org":           {PerSecond: 1, Burst: 1, BoundedQueue: true},
	"data.metabrainz.org":        {PerSecond: 1, Burst: 1},
	"metabrainz.org":             {PerSecond: 1, Burst: 1},
}

func PacedHosts() map[string]HostLimit { return maps.Clone(hostLimits) }

var hostRefusalStatuses = map[string][]int{
	"musicbrainz.org": {statusServiceUnavailable},
}

func IsRefusal(host string, status int) bool {
	if status == statusForbidden || status == statusTooManyRequests {
		return true
	}
	for _, s := range hostRefusalStatuses[host] {
		if s == status {
			return true
		}
	}
	return false
}
