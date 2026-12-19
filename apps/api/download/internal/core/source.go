package core

type FetchedAudio struct {
	Path   string
	Format SourceFormat
}

type SourceFormat struct {
	ID    SourceFormatID
	Codec string
	Kbps  int
}

const MuxedFallbackFormatID = "18"

func (f SourceFormat) IsMuxedFallback() bool { return f.ID == MuxedFallbackFormatID }

func (f SourceFormat) IsLowBitrate(floorKbps int) bool {
	if floorKbps <= 0 {
		return false
	}
	return f.ID == MuxedFallbackFormatID || (f.Kbps > 0 && f.Kbps < floorKbps)
}

type SourceKind string

const (
	OfficialAudio SourceKind = "art_track"
	OfficialVideo SourceKind = "official_video"
	LabelUpload   SourceKind = "label_upload"
	FanUpload     SourceKind = "fan_upload"
	UserUpload    SourceKind = "user_upload"
)

func (k SourceKind) IsOfficial() bool {
	return k == OfficialAudio || k == OfficialVideo || k == LabelUpload
}

type SourceName string
