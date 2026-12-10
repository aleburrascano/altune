package handler

import (
	"altune/api/platform/monitoring/internal/ports"
	"time"
)

const defaultQualityWindowDays = 30

const maxQualityWindowDays = 365

const qualityLatestN = 200

const defaultQualityTimeout = 5 * time.Second

func emptyDiscographyQualityResponse(windowDays int, groupBy ports.DiscographyGroupBy) discographyQualityResponse {
	return discographyQualityResponse{
		WindowDays: windowDays,
		GroupBy:    string(groupBy),
		Cases:      []discographyCaseDTO{},
	}
}

func groupByFromQuery(raw string) (ports.DiscographyGroupBy, error) {
	if raw == "" {
		return ports.GroupByArtist, nil
	}
	groupBy, err := ports.ParseDiscographyGroupBy(raw)
	if err != nil {
		return "", invalidGroupBy(err)
	}
	return groupBy, nil
}
