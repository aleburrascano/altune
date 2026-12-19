package core

import (
	"altune/api/shared/correlation"
	"altune/api/shared/ids"
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

type PipelineEventName string

const (
	PipelineGradeWritten        PipelineEventName = "grade_written"
	PipelineVersionChecked      PipelineEventName = "version_checked"
	PipelineLengthMeasured      PipelineEventName = "length_measured"
	PipelineSourceFormatWritten PipelineEventName = "source_format_written"
	PipelineTrackBelowFloor     PipelineEventName = "track_below_floor"
	PipelineUpgradeStored       PipelineEventName = "upgrade_stored"
)

type PipelineFields map[string]json.RawMessage

func (f PipelineFields) Bool(key string, value bool) {
	f[key] = json.RawMessage(strconv.FormatBool(value))
}

func (f PipelineFields) Int(key string, value int64) {
	f[key] = json.RawMessage(strconv.FormatInt(value, 10))
}

func (f PipelineFields) Word(key, value string) { f[key] = json.RawMessage(strconv.Quote(value)) }

type PipelineEvent struct {
	UserID      ids.UserId
	TrackID     ids.TrackId
	Name        PipelineEventName
	Subject     string
	Correlation correlation.ID
	Fields      PipelineFields
	OccurredAt  time.Time
}

const EventOutboxRetention = 7 * 24 * time.Hour

type OutboxEvent struct {
	PipelineEvent
	Attempts int
}

func (e PipelineEvent) EventID() PipelineEventID {
	return PipelineEventID(ids.Derived(e.TrackID.String(), string(e.Name), e.Subject))
}

func UpgradeJourney(trackID ids.TrackId) correlation.ID {
	return correlation.Lenient(ids.Derived(trackID.String(), "upgrade-journey"))
}

func GradeWire(g Grade) (string, bool) {
	switch g {
	case GradeA, GradeAUser:
		return "A", true
	case GradeB, GradeC, GradeD, GradeF:
		return string(g), true
	case BestAvailable:
		return "", false
	}
	return "", false
}

func SourceKindWire(k SourceKind) string {
	switch k {
	case OfficialAudio:
		return "official_art_track"
	case LabelUpload, FanUpload, UserUpload:
		return "upload"
	case OfficialVideo:
		return "other"
	}
	return "other"
}

func CodecWire(codec string) string {
	c := strings.ToLower(codec)
	switch {
	case strings.HasPrefix(c, "mp4a"), c == "aac":
		return "aac"
	case strings.HasPrefix(c, "opus"):
		return "opus"
	case strings.HasPrefix(c, "vorbis"):
		return "vorbis"
	case c == "mp3", strings.HasPrefix(c, "mp3"):
		return "mp3"
	}
	return "other"
}

func TitleLabelWire(labels []string) string {
	if len(labels) == 0 {
		return "none"
	}
	switch labels[0] {
	case "live", "cover", "karaoke", "remix", "slowed":
		return labels[0]
	case "sped up":
		return "sped_up"
	}
	return "other"
}
