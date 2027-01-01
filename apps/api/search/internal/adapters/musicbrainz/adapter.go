package musicbrainz

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/ports"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

const musicbrainzAPIBaseURL = "https://musicbrainz.org/ws/2"

type MusicBrainzAdapter struct {
	client    *http.Client
	userAgent string
}

func NewMusicBrainzAdapter(client *http.Client, userAgent string) *MusicBrainzAdapter {
	return &MusicBrainzAdapter{client: client, userAgent: userAgent}
}

func (a *MusicBrainzAdapter) RecordingsByISRC(ctx context.Context, isrc string) ([]ports.ISRCRecording, error) {
	isrc = strings.ToUpper(strings.TrimSpace(isrc))
	if isrc == "" {
		return nil, nil
	}
	u := fmt.Sprintf(musicbrainzAPIBaseURL+"/isrc/%s?fmt=json", url.PathEscape(isrc))
	status, rawBody, err := outbound.GetBytes(ctx, a.client, u,
		outbound.WithHeader("User-Agent", a.userAgent),
		outbound.WithHeader("Accept", "application/json"))
	if status == http.StatusNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("musicbrainz isrc status %d: %w", status, err)
	}

	return parseISRCRecordings(rawBody)
}

func (a *MusicBrainzAdapter) RecordingByMBID(ctx context.Context, mbid string) (ports.MusicBrainzRecording, bool, error) {
	mbid = strings.ToLower(strings.TrimSpace(mbid))
	if mbid == "" {
		return ports.MusicBrainzRecording{}, false, nil
	}
	u := fmt.Sprintf(musicbrainzAPIBaseURL+"/recording/%s?inc=isrcs+artist-credits&fmt=json", url.PathEscape(mbid))
	status, rawBody, err := outbound.GetBytes(ctx, a.client, u,
		outbound.WithHeader("User-Agent", a.userAgent),
		outbound.WithHeader("Accept", "application/json"))
	if status == http.StatusNotFound {
		return ports.MusicBrainzRecording{}, false, nil
	}
	if err != nil {
		return ports.MusicBrainzRecording{}, false, fmt.Errorf("musicbrainz recording status %d: %w", status, err)
	}
	return parseRecordingFacts(rawBody)
}

func (a *MusicBrainzAdapter) getMB(ctx context.Context, what, path string) (int, []byte, error) {
	status, rawBody, err := outbound.GetBytes(ctx, a.client, musicbrainzAPIBaseURL+path,
		outbound.WithHeader("User-Agent", a.userAgent),
		outbound.WithHeader("Accept", "application/json"))
	if status == http.StatusNotFound {
		return status, nil, nil
	}
	if err != nil {
		return status, nil, fmt.Errorf("musicbrainz %s status %d: %w", what, status, err)
	}
	return status, rawBody, nil
}

func (a *MusicBrainzAdapter) WorkRecordings(ctx context.Context, recordingMBID string) ([]ports.MusicBrainzWorkRecording, error) {
	recordingMBID = strings.ToLower(strings.TrimSpace(recordingMBID))
	if recordingMBID == "" {
		return nil, nil
	}
	workIDs, err := a.performanceWorkIDs(ctx, recordingMBID)
	if err != nil {
		return nil, err
	}
	var out []ports.MusicBrainzWorkRecording
	seen := map[string]bool{recordingMBID: true}
	for _, workID := range workIDs {
		found, err := a.recordingsOfWork(ctx, workID)
		if err != nil {
			return nil, err
		}
		out = appendUnseen(out, seen, found)
	}
	return out, nil
}

func (a *MusicBrainzAdapter) performanceWorkIDs(ctx context.Context, recordingMBID string) ([]string, error) {
	var rec mbRecordingWorkRels
	found, err := a.getMBJSON(ctx, "recording work-rels",
		fmt.Sprintf("/recording/%s?inc=work-rels+artist-credits&fmt=json", url.PathEscape(recordingMBID)), &rec)
	if err != nil || !found {
		return nil, err
	}
	var workIDs []string
	for _, rel := range rec.Relations {
		if rel.Type != performanceRelation || rel.Work == nil || rel.Work.ID == "" || slices.Contains(workIDs, rel.Work.ID) {
			continue
		}
		workIDs = append(workIDs, rel.Work.ID)
	}
	if len(workIDs) > maxWorksPerRecording {
		workIDs = workIDs[:maxWorksPerRecording]
	}
	return workIDs, nil
}

func (a *MusicBrainzAdapter) getMBJSON(ctx context.Context, what, path string, dst any) (bool, error) {
	status, rawBody, err := a.getMB(ctx, what, path)
	if err != nil {
		return false, err
	}
	if status == http.StatusNotFound {
		return false, nil
	}
	if err := json.Unmarshal(rawBody, dst); err != nil {
		return false, fmt.Errorf("musicbrainz %s: %w", what, err)
	}
	return true, nil
}

func (a *MusicBrainzAdapter) recordingsOfWork(ctx context.Context, workID string) ([]ports.MusicBrainzWorkRecording, error) {
	var work mbWorkRecordingRels
	found, err := a.getMBJSON(ctx, "work recording-rels",
		fmt.Sprintf("/work/%s?inc=recording-rels+artist-credits&fmt=json", url.PathEscape(workID)), &work)
	if err != nil || !found {
		return nil, err
	}
	var out []ports.MusicBrainzWorkRecording
	for _, rel := range work.Relations {
		if rel.TargetType != "recording" || rel.Recording == nil || rel.Recording.ID == "" {
			continue
		}
		out = append(out, workRecording(rel.Recording, slices.Contains(rel.Attributes, liveAttribute)))
	}
	return out, nil
}

func (a *MusicBrainzAdapter) RecordingDetail(ctx context.Context, mbid string) (ports.MusicBrainzRecordingDetail, bool, error) {
	mbid = strings.ToLower(strings.TrimSpace(mbid))
	if mbid == "" {
		return ports.MusicBrainzRecordingDetail{}, false, nil
	}
	var rec mbRecordingDetailResponse
	found, err := a.getMBJSON(ctx, "recording detail",
		fmt.Sprintf("/recording/%s?inc=isrcs+artist-credits+releases&fmt=json", url.PathEscape(mbid)), &rec)
	if err != nil || !found || rec.ID == "" {
		return ports.MusicBrainzRecordingDetail{}, false, err
	}
	return recordingDetail(rec), true, nil
}
