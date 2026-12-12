package domain

import "time"

const RefusalRetention = ClientEventRetention

const (
	statusBadRequest      = 400
	statusUnauthorized    = 401
	statusForbidden       = 403
	statusTooLarge        = 413
	statusUnprocessable   = 422
	statusTooManyRequests = 429
	statusServerError     = 500
)

type RefusalChannel string

const (
	RefusalChannelClient RefusalChannel = "client_events"
	RefusalChannelSearch RefusalChannel = "search_events"
	RefusalChannelOpen   RefusalChannel = "open_client_events"
)

type RefusalPlatform string

const (
	RefusalPlatformWeb       RefusalPlatform = "web"
	RefusalPlatformIOS       RefusalPlatform = "ios"
	RefusalPlatformSynthetic RefusalPlatform = "synthetic"
	RefusalPlatformOther     RefusalPlatform = "other"
)

type RefusalReason string

const (
	RefusalInvalid      RefusalReason = "invalid"
	RefusalUnauthorized RefusalReason = "unauthorized"
	RefusalTooLarge     RefusalReason = "too_large"
	RefusalRateLimited  RefusalReason = "rate_limited"
	RefusalUnavailable  RefusalReason = "unavailable"
	RefusalRejected     RefusalReason = "rejected"
)

func RefusalChannels() []RefusalChannel {
	return []RefusalChannel{RefusalChannelClient, RefusalChannelSearch, RefusalChannelOpen}
}

func RefusalPlatforms() []RefusalPlatform {
	return []RefusalPlatform{RefusalPlatformWeb, RefusalPlatformIOS, RefusalPlatformSynthetic, RefusalPlatformOther}
}

const CoveragePlatformServer RefusalPlatform = ServerPlatform

func CoveragePlatforms() []RefusalPlatform {
	return []RefusalPlatform{RefusalPlatformWeb, RefusalPlatformIOS, RefusalPlatformSynthetic, CoveragePlatformServer, RefusalPlatformOther}
}

func CoveragePlatformOf(raw string) RefusalPlatform {
	if raw == ServerPlatform {
		return CoveragePlatformServer
	}
	return RefusalPlatformOf(raw)
}

func RefusalReasons() []RefusalReason {
	return []RefusalReason{RefusalInvalid, RefusalUnauthorized, RefusalTooLarge, RefusalRateLimited, RefusalUnavailable, RefusalRejected}
}

func RefusalReasonOf(status int) (RefusalReason, bool) {
	switch {
	case status < statusBadRequest:
		return "", false
	case status == statusBadRequest || status == statusUnprocessable:
		return RefusalInvalid, true
	case status == statusUnauthorized || status == statusForbidden:
		return RefusalUnauthorized, true
	case status == statusTooLarge:
		return RefusalTooLarge, true
	case status == statusTooManyRequests:
		return RefusalRateLimited, true
	case status >= statusServerError:
		return RefusalUnavailable, true
	default:
		return RefusalRejected, true
	}
}

func RefusalPlatformOf(raw string) RefusalPlatform {
	for _, p := range []RefusalPlatform{RefusalPlatformWeb, RefusalPlatformIOS, RefusalPlatformSynthetic} {
		if string(p) == raw {
			return p
		}
	}
	return RefusalPlatformOther
}

type RefusalKey struct {
	Hour     time.Time
	Channel  RefusalChannel
	Platform RefusalPlatform
	Reason   RefusalReason
}

type RefusalDelta struct {
	Key   RefusalKey
	Count uint64
}

func RefusalHourOf(t time.Time) time.Time {
	return t.UTC().Truncate(time.Hour)
}

type CoverageChannel struct {
	Channel    RefusalChannel
	Events     int64
	EventTypes int64
}

type CoveragePlatform struct {
	Platform      RefusalPlatform
	Channels      []CoverageChannel
	EventsTotal   int64
	RefusalsTotal int64
	Refusals      map[RefusalReason]int64
}

type CoverageReport struct {
	Since     time.Time
	Until     time.Time
	QueryMs   int64
	Platforms []CoveragePlatform
}

func EmptyCoverage(since, until time.Time) CoverageReport {
	report := CoverageReport{Since: since.UTC(), Until: until.UTC()}
	for _, p := range CoveragePlatforms() {
		cp := CoveragePlatform{Platform: p, Refusals: map[RefusalReason]int64{}}
		for _, c := range RefusalChannels() {
			cp.Channels = append(cp.Channels, CoverageChannel{Channel: c})
		}
		for _, r := range RefusalReasons() {
			cp.Refusals[r] = 0
		}
		report.Platforms = append(report.Platforms, cp)
	}
	return report
}

func (r *CoverageReport) AddEvents(p RefusalPlatform, c RefusalChannel, events, types int64) {
	for i := range r.Platforms {
		if r.Platforms[i].Platform != p {
			continue
		}
		for j := range r.Platforms[i].Channels {
			if r.Platforms[i].Channels[j].Channel == c {
				r.Platforms[i].Channels[j].Events += events
				r.Platforms[i].Channels[j].EventTypes += types
				r.Platforms[i].EventsTotal += events
			}
		}
	}
}

func (r *CoverageReport) AddRefusals(p RefusalPlatform, reason RefusalReason, count int64) {
	for i := range r.Platforms {
		if r.Platforms[i].Platform == p {
			r.Platforms[i].Refusals[reason] += count
			r.Platforms[i].RefusalsTotal += count
		}
	}
}
