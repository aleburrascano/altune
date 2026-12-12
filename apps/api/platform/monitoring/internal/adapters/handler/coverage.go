package handler

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/shared/apierror"
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	defaultCoverageWindowHours = 24
	maxCoverageWindowHours     = 168
	coverageTimeout            = 10 * time.Second
)

var errCoverageTimeout = apierror.NewError(apierror.CodeObserveQualityTimeout, "telemetry coverage query timed out")

func readCoverage(parent context.Context, reader ports.CoverageReader, since, until time.Time) (domain.CoverageReport, error) {
	if reader == nil {
		return domain.EmptyCoverage(since, until), nil
	}
	ctx, cancel := context.WithTimeout(parent, coverageTimeout)
	defer cancel()
	report, err := reader.Coverage(ctx, since, until)
	if err != nil {
		return domain.CoverageReport{}, fmt.Errorf("telemetry coverage: %w", err)
	}
	return report, nil
}

func mapCoverageError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", errCoverageTimeout, err)
	}
	return err
}

func coverageWire(hours int, report domain.CoverageReport) coverageResponse {
	out := coverageResponse{
		WindowHours: hours, Since: report.Since, Until: report.Until, QueryMs: report.QueryMs,
		Platforms: make([]coveragePlatformDTO, 0, len(report.Platforms)),
	}
	for _, p := range report.Platforms {
		channels := make([]coverageChannelDTO, 0, len(p.Channels))
		for _, c := range p.Channels {
			channels = append(channels, coverageChannelDTO{Channel: CoverageChannelName(c.Channel), Events: c.Events, EventTypes: c.EventTypes})
		}
		out.Platforms = append(out.Platforms, coveragePlatformDTO{
			Platform: CoveragePlatformName(p.Platform), Channels: channels,
			EventsTotal: p.EventsTotal, RefusalsTotal: p.RefusalsTotal,
			Refusals: coverageRefusalsDTO{
				Invalid: p.Refusals[domain.RefusalInvalid], Unauthorized: p.Refusals[domain.RefusalUnauthorized],
				TooLarge: p.Refusals[domain.RefusalTooLarge], RateLimited: p.Refusals[domain.RefusalRateLimited],
				Unavailable: p.Refusals[domain.RefusalUnavailable], Rejected: p.Refusals[domain.RefusalRejected],
			},
		})
	}
	return out
}
