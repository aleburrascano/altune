package downloadfromsearch

import (
	"altune/api/download"
	"altune/api/search"
	"context"
	"fmt"
)

type musicBrainz interface {
	RecordingsByISRC(ctx context.Context, isrc string) ([]search.ISRCRecording, error)
	RecordingByMBID(ctx context.Context, mbid string) (search.MusicBrainzRecording, bool, error)
	WorkRecordings(ctx context.Context, recordingMBID string) ([]search.MusicBrainzWorkRecording, error)
	RecordingDetail(ctx context.Context, mbid string) (search.MusicBrainzRecordingDetail, bool, error)
}

type Recordings struct {
	musicBrainz musicBrainz
}

var (
	_ download.ISRCLookup        = Recordings{}
	_ download.RecordingLookup   = Recordings{}
	_ download.RerecordingLookup = Recordings{}
)

func NewRecordings(mb musicBrainz) Recordings {
	return Recordings{musicBrainz: mb}
}

func (r Recordings) RecordingsByISRC(ctx context.Context, isrc download.ISRC) ([]download.ISRCRecording, error) {
	found, err := r.musicBrainz.RecordingsByISRC(ctx, string(isrc))
	if err != nil {
		return nil, fmt.Errorf("recordings by isrc: %w", err)
	}
	recordings := make([]download.ISRCRecording, len(found))
	for i, rec := range found {
		recordings[i] = download.ISRCRecording{MBID: download.MBID(rec.MBID), Duration: rec.Duration}
	}
	return recordings, nil
}

func (r Recordings) RecordingByMBID(ctx context.Context, mbid download.MBID) (download.RecordingFacts, bool, error) {
	recording, found, err := r.musicBrainz.RecordingByMBID(ctx, string(mbid))
	if err != nil {
		return download.RecordingFacts{}, false, fmt.Errorf("look up recording %s: %w", mbid, err)
	}
	return download.RecordingFacts{
		MBID:           download.MBID(recording.MBID),
		Title:          recording.Title,
		Disambiguation: recording.Disambiguation,
		Artists:        recording.Artists,
		ISRCs:          isrcsOf(recording.ISRCs),
		Duration:       recording.Duration,
	}, found, nil
}

func (r Recordings) WorkRecordings(ctx context.Context, recordingMBID download.MBID) ([]download.WorkRecording, error) {
	found, err := r.musicBrainz.WorkRecordings(ctx, string(recordingMBID))
	if err != nil {
		return nil, fmt.Errorf("work recordings: %w", err)
	}
	recordings := make([]download.WorkRecording, len(found))
	for i, rec := range found {
		recordings[i] = download.WorkRecording{
			MBID: download.MBID(rec.MBID), Title: rec.Title, Disambiguation: rec.Disambiguation,
			ArtistIDs: mbidsOf(rec.ArtistIDs), Live: rec.Live,
		}
	}
	return recordings, nil
}

func (r Recordings) RecordingDetail(ctx context.Context, mbid download.MBID) (download.RecordingDetail, bool, error) {
	detail, found, err := r.musicBrainz.RecordingDetail(ctx, string(mbid))
	if err != nil {
		return download.RecordingDetail{}, false, fmt.Errorf("musicbrainz recording detail: %w", err)
	}
	if !found {
		return download.RecordingDetail{}, false, nil
	}
	return download.RecordingDetail{
		MBID:             download.MBID(detail.MBID),
		Title:            detail.Title,
		ArtistIDs:        mbidsOf(detail.ArtistIDs),
		ISRCs:            isrcsOf(detail.ISRCs),
		Duration:         detail.Duration,
		FirstReleaseDate: detail.FirstReleaseDate,
		Releases:         releasesOf(detail.Releases),
	}, true, nil
}

func mbidsOf(ids []string) []download.MBID {
	if ids == nil {
		return nil
	}
	out := make([]download.MBID, len(ids))
	for i, id := range ids {
		out[i] = download.MBID(id)
	}
	return out
}

func isrcsOf(texts []string) []download.ISRC {
	if texts == nil {
		return nil
	}
	out := make([]download.ISRC, len(texts))
	for i, text := range texts {
		out[i] = download.ISRC(text)
	}
	return out
}

const officialReleaseStatus = "Official"

func releasesOf(found []search.MusicBrainzRelease) []download.RecordingRelease {
	if len(found) == 0 {
		return nil
	}
	releases := make([]download.RecordingRelease, len(found))
	for i, rel := range found {
		releases[i] = download.RecordingRelease{Title: rel.Title, Date: rel.Date, IsOfficial: rel.Status == officialReleaseStatus}
	}
	return releases
}
