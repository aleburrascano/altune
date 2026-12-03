package goapi

import (
	"altune/go-api/internal/overseer/internal/domain"
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	observeClientSLIPath          = "/observe/slis/client"
	observeHealthPath             = "/observe/health"
	observeMetricsLivePath        = "/observe/metrics/live"
	observeEvalPath               = "/observe/eval"
	observeAcquisitionPath        = "/observe/acquisition"
	observeDiscographyQualityPath = "/observe/quality/discography"
	observePostgresPath           = "/observe/postgres"
)

func (c *Client) AdminPgHealth(ctx context.Context) (domain.PostgresHealth, error) {
	var out PostgresHealthResponse
	if err := c.get(ctx, observePostgresPath, &out); err != nil {
		return domain.PostgresHealth{}, err
	}
	return fromPostgresHealth(out), nil
}

func (c *Client) AdminHealth(ctx context.Context) (domain.OperatorHealth, error) {
	var out HealthResponse
	if err := c.get(ctx, observeHealthPath, &out, http.StatusServiceUnavailable); err != nil {
		return domain.OperatorHealth{}, err
	}
	return fromHealthResponse(out), nil
}

func (c *Client) AdminMetricsLive(ctx context.Context) (domain.LiveMetrics, error) {
	var out LiveMetricsResponse
	if err := c.get(ctx, observeMetricsLivePath, &out); err != nil {
		return domain.LiveMetrics{}, err
	}
	return fromLiveMetrics(out), nil
}

func (c *Client) AdminProviderUsage(ctx context.Context) (domain.ProviderUsage, error) {
	var out LiveMetricsResponse
	if err := c.get(ctx, observeMetricsLivePath, &out); err != nil {
		return nil, err
	}
	return domain.ProviderUsage(mapMap(out.Providers, fromProviderOutcomes)), nil
}

func (c *Client) AdminEval(ctx context.Context) (domain.EvalStatus, error) {
	var out EvalStatusDTO
	if err := c.get(ctx, observeEvalPath, &out); err != nil {
		return domain.EvalStatus{}, err
	}
	return fromEvalStatus(out), nil
}

func (c *Client) AdminAcquisition(ctx context.Context) (domain.AcquisitionStatus, error) {
	var out AcquisitionStatusDTO
	if err := c.get(ctx, observeAcquisitionPath, &out); err != nil {
		return domain.AcquisitionStatus{}, err
	}
	return fromAcquisitionStatus(out), nil
}

func (c *Client) AdminClientSLI(ctx context.Context, since, until time.Time) (domain.ClientSLICounts, error) {
	var out ClientSLIResponse
	query := url.Values{"since_ms": {strconv.FormatInt(since.UnixMilli(), 10)}, "until_ms": {strconv.FormatInt(until.UnixMilli(), 10)}}
	if err := c.get(ctx, observeClientSLIPath+"?"+query.Encode(), &out); err != nil {
		return domain.ClientSLICounts{}, err
	}
	return fromClientSLI(out), nil
}

func (c *Client) AdminDiscographyQuality(ctx context.Context) (domain.DiscographyQuality, error) {
	var out DiscographyQualityResponse
	if err := c.get(ctx, observeDiscographyQualityPath, &out); err != nil {
		return domain.DiscographyQuality{}, err
	}
	return fromDiscographyQuality(out), nil
}
