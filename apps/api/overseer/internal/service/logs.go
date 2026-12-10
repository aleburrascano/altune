package service

import (
	"altune/api/overseer/internal/domain"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const logCapacity = 200

var errLogsSourceDown = errors.New("logs: go-api log source unreachable")

type logsSource interface {
	Run(ctx context.Context) error
	Records() <-chan domain.LogRecord
	Status() domain.Status
	Health() (domain.Status, error)
	Drain() []domain.LogRecord
	Dropped() int
}

type LogsBucket struct {
	domain.Inert
	records  domain.Store
	src      logsSource
	minLevel string
	start    starter
}

type LogsDeps struct {
	Source   logsSource
	MinLevel string
}

func NewLogsBucket(deps LogsDeps) *LogsBucket {
	src := deps.Source
	if src == nil {
		src = logsNewNullSource()
	}
	return &LogsBucket{
		records:  domain.NewRingStore(logCapacity),
		src:      src,
		minLevel: strings.TrimSpace(deps.MinLevel),
	}
}

func (b *LogsBucket) Meta() domain.Meta {
	return domain.Meta{ID: "logs", Title: "Logs"}
}

func (b *LogsBucket) Start(ctx context.Context) {
	b.start.start(ctx, "logs: source pump panicked", func() { _ = b.src.Run(ctx) })
}

func (b *LogsBucket) Collect(ctx context.Context) ([]domain.Signal, error) {
	signals := b.drain()
	if len(signals) == 0 && b.src.Status() == domain.StatusDown {
		return nil, errLogsSourceDown
	}
	return signals, nil
}

func (b *LogsBucket) drain() []domain.Signal {
	var signals []domain.Signal
	for _, rec := range b.src.Drain() {
		signals = append(signals, logsToSignal(rec))
	}
	return signals
}

func (b *LogsBucket) Store(ctx context.Context, signals []domain.Signal) {
	for _, s := range signals {
		b.records.Add(s)
	}
}

type LogsData struct {
	Records  []domain.LogRecord
	MinLevel string
	Dropped  int
}

func (b *LogsBucket) Snapshot() domain.Snapshot {
	records := filteredRecords(b.records.Snapshot(), b.minLevel)
	updated := time.Time{}
	if n := len(records); n > 0 {
		updated = records[n-1].Time
	}
	severity, headline := logsHealth(records)
	status, failure := domain.StreamStatus(b.src)
	return domain.Snapshot{
		ID:        b.Meta().ID,
		Title:     b.Meta().Title,
		State:     domain.State(status.PanelState()),
		Reason:    status.PanelReason(failure),
		Severity:  severity,
		Headline:  headline,
		UpdatedAt: updated,
		Data:      LogsData{Records: records, MinLevel: effectiveLevel(b.minLevel), Dropped: TotalDropped(b.src.Dropped(), b.records.Dropped())},
	}
}

func logsToSignal(rec domain.LogRecord) domain.Signal {
	payload := encodeRecord(redactSensitiveFields(rec))
	return domain.Signal{At: rec.Time, Kind: normalizeLevel(rec.Level), Text: string(payload)}
}

const redactedValue = "[REDACTED]"

var sensitiveKeyMarkers = []string{
	"token",
	"authorization",
	"password",
	"passwd",
	"secret",
	"email",
	"credential",
	"apikey",
	"accesskey",
	"privatekey",
	"bearer",
	"cookie",
}

func redactSensitiveFields(rec domain.LogRecord) domain.LogRecord {
	if len(rec.Fields) == 0 {
		return rec
	}
	redacted := make(map[string]string, len(rec.Fields))
	for key, value := range rec.Fields {
		if isSensitiveKey(key) {
			value = redactedValue
		}
		redacted[key] = value
	}
	rec.Fields = redacted
	return rec
}

func isSensitiveKey(name string) bool {
	normalized := normalizeKey(name)
	for _, marker := range sensitiveKeyMarkers {
		if strings.Contains(normalized, marker) {
			return true
		}
	}
	return false
}

func normalizeKey(name string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			return r
		default:
			return -1
		}
	}, strings.ToLower(name))
}

func encodeRecord(rec domain.LogRecord) []byte {
	fields := map[string]any{"time": rec.Time, "level": rec.Level, "msg": rec.Message}
	if len(rec.Fields) > 0 {
		fields["attrs"] = rec.Fields
	}
	payload, err := json.Marshal(fields)
	if err != nil {
		return []byte("{}")
	}
	return payload
}

func decodeRecordText(text string) (domain.LogRecord, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &raw); err != nil {
		return domain.LogRecord{}, fmt.Errorf("decode log record: %w", err)
	}
	var rec domain.LogRecord
	for key, target := range map[string]any{"time": &rec.Time, "level": &rec.Level, "msg": &rec.Message, "attrs": &rec.Fields} {
		value, present := raw[key]
		if !present {
			continue
		}
		if err := json.Unmarshal(value, target); err != nil {
			return domain.LogRecord{}, fmt.Errorf("decode log record %s: %w", key, err)
		}
	}
	return rec, nil
}

func decodeRecord(s domain.Signal) domain.LogRecord {
	rec, err := decodeRecordText(s.Text)
	if err != nil {
		return domain.LogRecord{Time: s.At, Level: s.Kind}
	}
	if rec.Level == "" {
		rec.Level = s.Kind
	}
	return rec
}

type logsNullSource struct{ records chan domain.LogRecord }

func logsNewNullSource() *logsNullSource {
	return &logsNullSource{records: make(chan domain.LogRecord)}
}

func (n *logsNullSource) Run(ctx context.Context) error    { <-ctx.Done(); return ctx.Err() }
func (n *logsNullSource) Records() <-chan domain.LogRecord { return n.records }
func (n *logsNullSource) Status() domain.Status            { return domain.StatusDown }

func (n *logsNullSource) LastError() error {
	return &domain.SourceDownError{Op: "stream", Err: errLogsSourceDown}
}

func (n *logsNullSource) Health() (domain.Status, error) { return domain.StatusDown, n.LastError() }

func (n *logsNullSource) Drain() []domain.LogRecord { return nil }

func (n *logsNullSource) Dropped() int { return 0 }

func (LogsData) IsBucketData() {}
