package service

import (
	"altune/go-api/internal/overseer/internal/domain"
	"fmt"
	"strings"
)

func filteredRecords(records []domain.Signal, minLevel string) []domain.LogRecord {
	threshold := levelRank(minLevel)
	out := make([]domain.LogRecord, 0, len(records))
	for _, s := range records {
		if levelRank(s.Kind) < threshold {
			continue
		}
		rec := decodeRecord(s)
		rec.Level = normalizeLevel(rec.Level)
		out = append(out, rec)
	}
	return out
}

func logsHealth(records []domain.LogRecord) (domain.Severity, string) {
	errorLines, warnLines := countLevel(records, "ERROR"), countLevel(records, "WARN")
	headline := fmt.Sprintf("%d errors · %d warnings · %d lines", errorLines, warnLines, len(records))
	switch {
	case errorLines > 0:
		return domain.SeverityCritical, headline
	case warnLines > 0:
		return domain.SeverityWarn, headline
	default:
		return domain.SeverityOK, headline
	}
}

func countLevel(records []domain.LogRecord, level string) int {
	n := 0
	for _, rec := range records {
		if normalizeLevel(rec.Level) == level {
			n++
		}
	}
	return n
}

func effectiveLevel(minLevel string) string {
	if levelRank(minLevel) <= levelRank("DEBUG") {
		return "ALL"
	}
	return normalizeLevel(minLevel)
}

const levelRankError = 3

func levelRank(level string) int {
	switch {
	case strings.HasPrefix(strings.ToUpper(level), "ERROR"):
		return levelRankError
	case strings.HasPrefix(strings.ToUpper(level), "WARN"):
		return 2
	case strings.HasPrefix(strings.ToUpper(level), "INFO"):
		return 1
	default:
		return 0
	}
}

func normalizeLevel(level string) string {
	trimmed := strings.TrimSpace(level)
	if trimmed == "" {
		return "INFO"
	}
	switch {
	case strings.HasPrefix(strings.ToUpper(trimmed), "ERROR"):
		return "ERROR"
	case strings.HasPrefix(strings.ToUpper(trimmed), "WARN"):
		return "WARN"
	case strings.HasPrefix(strings.ToUpper(trimmed), "INFO"):
		return "INFO"
	case strings.HasPrefix(strings.ToUpper(trimmed), "DEBUG"):
		return "DEBUG"
	default:
		return trimmed
	}
}
