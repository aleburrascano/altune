package shell

import (
	"altune/api/overseer/internal/core"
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
	Records() <-chan core.LogRecord
	Status() core.Status
	Health() (core.Status, error)
	Drain() []core.LogRecord
	Dropped() int
}

type LogsBucket struct {
	core.Inert
	records  core.Store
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
		records:  core.NewRingStore(logCapacity),
		src:      src,
		minLevel: strings.TrimSpace(deps.MinLevel),
	}
}

func (b *LogsBucket) Meta() core.Meta {
	return core.Meta{ID: "logs", Title: "Logs"}
}

func (b *LogsBucket) Start(ctx context.Context) {
	b.start.start(ctx, "logs: source pump panicked", func() { _ = b.src.Run(ctx) })
}

func (b *LogsBucket) Collect(ctx context.Context) ([]core.Signal, error) {
	signals := b.drain()
	if len(signals) == 0 && b.src.Status() == core.StatusDown {
		return nil, errLogsSourceDown
	}
	return signals, nil
}

func (b *LogsBucket) drain() []core.Signal {
	var signals []core.Signal
	for _, rec := range b.src.Drain() {
		signals = append(signals, logsToSignal(rec))
	}
	return signals
}

func (b *LogsBucket) Store(ctx context.Context, signals []core.Signal) {
	for _, s := range signals {
		b.records.Add(s)
	}
}

type LogsData struct {
	Records  []core.LogRecord
	MinLevel string
	Dropped  int
}

func (b *LogsBucket) Snapshot() core.Snapshot {
	records := filteredRecords(b.records.Snapshot(), b.minLevel)
	updated := time.Time{}
	if n := len(records); n > 0 {
		updated = records[n-1].Time
	}
	severity, headline := logsHealth(records)
	status, failure := core.StreamStatus(b.src)
	return core.Snapshot{
		ID:        b.Meta().ID,
		Title:     b.Meta().Title,
		State:     core.State(status.PanelState()),
		Reason:    status.PanelReason(failure),
		Severity:  severity,
		Headline:  headline,
		UpdatedAt: updated,
		Data:      LogsData{Records: records, MinLevel: effectiveLevel(b.minLevel), Dropped: TotalDropped(b.src.Dropped(), b.records.Dropped())},
	}
}

func logsToSignal(rec core.LogRecord) core.Signal {
	payload := encodeRecord(redactSensitiveFields(rec))
	return core.Signal{At: rec.Time, Kind: normalizeLevel(rec.Level), Text: string(payload)}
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

func redactSensitiveFields(rec core.LogRecord) core.LogRecord {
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

func encodeRecord(rec core.LogRecord) []byte {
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

func decodeRecordText(text string) (core.LogRecord, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &raw); err != nil {
		return core.LogRecord{}, fmt.Errorf("decode log record: %w", err)
	}
	var rec core.LogRecord
	for key, target := range map[string]any{"time": &rec.Time, "level": &rec.Level, "msg": &rec.Message, "attrs": &rec.Fields} {
		value, present := raw[key]
		if !present {
			continue
		}
		if err := json.Unmarshal(value, target); err != nil {
			return core.LogRecord{}, fmt.Errorf("decode log record %s: %w", key, err)
		}
	}
	return rec, nil
}

func decodeRecord(s core.Signal) core.LogRecord {
	rec, err := decodeRecordText(s.Text)
	if err != nil {
		return core.LogRecord{Time: s.At, Level: s.Kind}
	}
	if rec.Level == "" {
		rec.Level = s.Kind
	}
	return rec
}

type logsNullSource struct{ records chan core.LogRecord }

func logsNewNullSource() *logsNullSource {
	return &logsNullSource{records: make(chan core.LogRecord)}
}

func (n *logsNullSource) Run(ctx context.Context) error  { <-ctx.Done(); return ctx.Err() }
func (n *logsNullSource) Records() <-chan core.LogRecord { return n.records }
func (n *logsNullSource) Status() core.Status            { return core.StatusDown }

func (n *logsNullSource) LastError() error {
	return &core.SourceDownError{Op: "stream", Err: errLogsSourceDown}
}

func (n *logsNullSource) Health() (core.Status, error) { return core.StatusDown, n.LastError() }

func (n *logsNullSource) Drain() []core.LogRecord { return nil }

func (n *logsNullSource) Dropped() int { return 0 }

func (LogsData) IsBucketData() {}
