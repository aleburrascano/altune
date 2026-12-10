package musicbrainz

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/adapters/providers"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/expiringcache"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/redact"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/singleflight"
)

const musicbrainzAPIBaseURL = "https://musicbrainz.org/ws/2"

type MusicBrainzAdapter struct {
	client    *http.Client
	userAgent string

	identityMemo *expiringcache.Memo[string, *ports.ArtistIdentity]
	releaseMemo  *expiringcache.Memo[string, []mbReleaseGroup]
	releaseSF    singleflight.Group
}

func NewMusicBrainzAdapter(client *http.Client, userAgent string, now clock.Func) *MusicBrainzAdapter {
	if now == nil {
		panic("musicbrainz.NewMusicBrainzAdapter: a clock is required")
	}
	return &MusicBrainzAdapter{
		client:       client,
		userAgent:    userAgent,
		identityMemo: newMBMemo[*ports.ArtistIdentity](now),
		releaseMemo:  newMBMemo[[]mbReleaseGroup](now),
	}
}

const (
	mbMemoTTL      = 6 * time.Hour
	mbMemoCapacity = 2048
)

func newMBMemo[V any](now clock.Func) *expiringcache.Memo[string, V] {
	return expiringcache.New[string, V](mbMemoTTL, mbMemoCapacity, now)
}

func (a *MusicBrainzAdapter) Name() domain.Provider { return domain.ProviderMusicBrainz }

func (a *MusicBrainzAdapter) SearchStructured(ctx context.Context, artist, track string, kinds map[domain.ResultKind]bool) ([]domain.SearchResult, error) {
	var results []domain.SearchResult
	for kind := range kinds {
		q := mbStructuredQuery(artist, track, kind)
		items, err := a.searchKind(ctx, q, kind)
		if err != nil {
			continue
		}
		results = append(results, items...)
	}
	return results, nil
}

func (a *MusicBrainzAdapter) searchKind(ctx context.Context, query string, kind domain.ResultKind) ([]domain.SearchResult, error) {
	entity := mbEntity(kind)
	u := fmt.Sprintf(musicbrainzAPIBaseURL+"/%s/?query=%s&fmt=json&limit=15",
		entity, url.QueryEscape(query))
	if kind == domain.ResultKindTrack {
		u += "&inc=isrcs"
	}

	status, rawBody, err := outbound.GetBytes(ctx, a.client, u,
		outbound.WithHeader("User-Agent", a.userAgent),
		outbound.WithHeader("Accept", "application/json"))
	if err != nil {
		return nil, fmt.Errorf("musicbrainz status %d: %w", status, err)
	}

	var results []domain.SearchResult
	switch kind {
	case domain.ResultKindTrack:
		var body mbRecordingResponse
		if err := json.Unmarshal(rawBody, &body); err != nil {
			return nil, fmt.Errorf("decode musicbrainz recording search: %w", err)
		}
		for _, rec := range body.Recordings {
			results = append(results, mapMBRecording(rec))
		}
	case domain.ResultKindArtist:
		var body mbArtistResponse
		if err := json.Unmarshal(rawBody, &body); err != nil {
			return nil, fmt.Errorf("decode musicbrainz artist search: %w", err)
		}
		for _, art := range body.Artists {
			results = append(results, mapMBArtist(art))
		}
	case domain.ResultKindAlbum:
		var body mbReleaseGroupResponse
		if err := json.Unmarshal(rawBody, &body); err != nil {
			return nil, fmt.Errorf("decode musicbrainz release group search: %w", err)
		}
		for _, rg := range body.ReleaseGroups {
			results = append(results, mapMBReleaseGroup(rg))
		}
	case domain.ResultKindUnknown, domain.ResultKindPlaylist:
	}
	return results, nil
}

func (a *MusicBrainzAdapter) getJSON(ctx context.Context, u string, out any) error {
	return outbound.GetJSON(ctx, a.client, u, out,
		outbound.WithHeader("User-Agent", a.userAgent),
		outbound.WithHeader("Accept", "application/json"))
}

func (a *MusicBrainzAdapter) fetchRecordingMatches(ctx context.Context, query string) ([]mbRecording, error) {
	u := fmt.Sprintf(musicbrainzAPIBaseURL+"/recording/?query=%s&fmt=json&limit=10",
		url.QueryEscape(providers.MbLuceneEscape(query)))
	var body mbRecordingResponse
	if err := a.getJSON(ctx, u, &body); err != nil {
		return nil, err
	}
	return body.Recordings, nil
}

func (a *MusicBrainzAdapter) Lookup(ctx context.Context, kind domain.ResultKind, mbid string) (domain.MusicBrainzEnrichment, error) {
	if mbid == "" {
		return domain.EmptyEnrichment(), nil
	}

	switch kind {
	case domain.ResultKindArtist:
		u := fmt.Sprintf(
			musicbrainzAPIBaseURL+"/artist/%s?inc=genres+ratings+url-rels&fmt=json",
			url.PathEscape(mbid),
		)
		var body mbLookupArtist
		if err := a.getJSON(ctx, u, &body); err != nil {
			return domain.EmptyEnrichment(), err
		}
		e := domain.EmptyEnrichment()
		e.MBID = domain.MusicBrainzID(mbid)
		e.Genres = sortedGenres(body.Genres)
		e.Rating = body.Rating.Value
		e.RatingVotes = body.Rating.VotesCount
		e.ExternalIDs = externalIDsFromRelations(body.Relations)
		return e, nil

	case domain.ResultKindAlbum:
		u := fmt.Sprintf(
			musicbrainzAPIBaseURL+"/release-group/%s?inc=genres+ratings&fmt=json",
			url.PathEscape(mbid),
		)
		var body mbLookupReleaseGroup
		if err := a.getJSON(ctx, u, &body); err != nil {
			return domain.EmptyEnrichment(), err
		}
		e := domain.EmptyEnrichment()
		e.MBID = domain.MusicBrainzID(mbid)
		e.Genres = sortedGenres(body.Genres)
		e.Rating = body.Rating.Value
		e.RatingVotes = body.Rating.VotesCount
		e.Year = parseBirthYear(body.FirstReleaseDate)
		e.PrimaryType = body.PrimaryType
		if len(body.SecondaryTypes) > 0 {
			e.SecondaryTypes = body.SecondaryTypes
		}
		return e, nil

	case domain.ResultKindUnknown, domain.ResultKindTrack, domain.ResultKindPlaylist:
		return domain.EmptyEnrichment(), nil
	}
	return domain.EmptyEnrichment(), nil
}

func (a *MusicBrainzAdapter) ResolveMBID(ctx context.Context, kind domain.ResultKind, title, subtitle string) (string, error) {
	titleNorm := music.NormalizeForMatch(title)
	if titleNorm == "" {
		return "", nil
	}
	subtitleNorm := music.NormalizeForMatch(subtitle)

	switch kind {
	case domain.ResultKindArtist:
		return a.findArtistMBID(ctx, title, titleNorm)
	case domain.ResultKindAlbum:
		return a.findAlbumMBID(ctx, title, titleNorm, subtitleNorm)
	case domain.ResultKindTrack:
		return a.findTrackMBID(ctx, title, titleNorm, subtitleNorm)
	case domain.ResultKindUnknown, domain.ResultKindPlaylist:
		return "", nil
	}
	return "", nil
}

func (a *MusicBrainzAdapter) findArtistMBID(ctx context.Context, title, titleNorm string) (string, error) {
	artists, err := a.fetchArtistMatches(ctx, title)
	if err != nil {
		return "", err
	}
	for _, art := range artists {
		if music.NormalizeForMatch(art.Name) == titleNorm {
			return art.ID, nil
		}
	}
	return "", nil
}

func (a *MusicBrainzAdapter) findAlbumMBID(ctx context.Context, title, titleNorm, subtitleNorm string) (string, error) {
	groups, err := a.fetchReleaseGroupMatches(ctx, title)
	if err != nil {
		return "", err
	}
	for _, rg := range groups {
		if music.NormalizeForMatch(rg.Title) != titleNorm {
			continue
		}
		if subtitleNorm != "" && !creditMatches(rg.ArtistCredit, subtitleNorm) {
			continue
		}
		return rg.ID, nil
	}
	return "", nil
}

func (a *MusicBrainzAdapter) findTrackMBID(ctx context.Context, title, titleNorm, subtitleNorm string) (string, error) {
	recs, err := a.fetchRecordingMatches(ctx, title)
	if err != nil {
		return "", err
	}
	for _, rec := range recs {
		if music.NormalizeForMatch(rec.Title) != titleNorm {
			continue
		}
		if subtitleNorm != "" && !creditMatches(rec.ArtistCredit, subtitleNorm) {
			continue
		}
		return rec.ID, nil
	}
	return "", nil
}

func (a *MusicBrainzAdapter) ResolveArtistIdentity(ctx context.Context, name string) (*ports.ArtistIdentity, error) {
	nameNorm := music.NormalizeForMatch(name)
	if id, ok := a.identityMemo.Get(nameNorm); ok {
		return id, nil
	}

	artists, err := a.fetchArtistMatches(ctx, name)
	if err != nil {
		return nil, err
	}

	var first *mbArtistItem
	candidateCount := 0
	for i := range artists {
		if music.NormalizeForMatch(artists[i].Name) != nameNorm {
			continue
		}
		candidateCount++
		if first == nil {
			first = &artists[i]
		}
	}
	if first == nil {
		return nil, domain.ErrArtistIdentityNotFound
	}
	if candidateCount > 1 {
		slog.InfoContext(ctx, "mb.multiple_name_matches",
			"name", name, "candidates", candidateCount,
			"picked_mbid", first.ID,
			"picked_disambiguation", first.Disambiguation,
		)
	}
	birthYear := parseBirthYear(first.LifeSpan.BeginDate)
	area := ""
	if first.Area != nil {
		area = first.Area.Name
	}
	identity := &ports.ArtistIdentity{
		MBID:           first.ID,
		Disambiguation: first.Disambiguation,
		BirthYear:      birthYear,
		Area:           area,
		ArtistType:     first.Type,
	}
	a.identityMemo.Put(nameNorm, identity)
	return identity, nil
}

func (a *MusicBrainzAdapter) resolveArtistMBID(ctx context.Context, name string) (string, error) {
	id, err := a.ResolveArtistIdentity(ctx, name)
	if errors.Is(err, domain.ErrArtistIdentityNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return id.MBID, nil
}

func (a *MusicBrainzAdapter) fetchArtistMatches(ctx context.Context, name string) ([]mbArtistItem, error) {
	u := fmt.Sprintf(musicbrainzAPIBaseURL+"/artist/?query=%s&fmt=json&limit=5",
		url.QueryEscape(providers.MbLuceneEscape(name)))

	var body mbArtistResponse
	if err := a.getJSON(ctx, u, &body); err != nil {
		return nil, err
	}
	return body.Artists, nil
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

func (a *MusicBrainzAdapter) ListArtistDiscography(ctx context.Context, artistName string) ([]domain.SearchResult, error) {
	mbid, err := a.resolveArtistMBID(ctx, artistName)
	if err != nil {
		return nil, err
	}
	if mbid == "" {
		return nil, nil
	}
	rgs, err := a.fetchReleaseGroups(ctx, mbid)
	var partial *domain.PartialResultError
	if err != nil && !errors.As(err, &partial) {
		return nil, err
	}
	results := make([]domain.SearchResult, 0, len(rgs))
	for _, rg := range rgs {
		results = append(results, mapMBReleaseGroup(rg))
	}
	return results, err
}

func (a *MusicBrainzAdapter) fetchReleaseGroupMatches(ctx context.Context, query string) ([]mbReleaseGroup, error) {
	u := fmt.Sprintf(musicbrainzAPIBaseURL+"/release-group/?query=%s&fmt=json&limit=10",
		url.QueryEscape(providers.MbLuceneEscape(query)))
	var body mbReleaseGroupResponse
	if err := a.getJSON(ctx, u, &body); err != nil {
		return nil, err
	}
	return body.ReleaseGroups, nil
}

func (a *MusicBrainzAdapter) ReleaseGroupTitles(ctx context.Context, mbid string) ([]string, error) {
	if mbid == "" {
		return nil, nil
	}
	rgs, err := a.fetchReleaseGroups(ctx, mbid)
	if err != nil {
		return nil, err
	}
	titles := make([]string, 0, len(rgs))
	for _, rg := range rgs {
		titles = append(titles, rg.Title)
	}
	return titles, nil
}

func (a *MusicBrainzAdapter) fetchReleaseGroups(ctx context.Context, mbid string) ([]mbReleaseGroup, error) {
	if rgs, ok := a.releaseMemo.Get(mbid); ok {
		return rgs, nil
	}
	ch := a.releaseSF.DoChan(mbid, func() (any, error) {
		if rgs, ok := a.releaseMemo.Get(mbid); ok {
			return rgs, nil
		}
		fctx, cancel := background.Detach(ctx, mbReleaseGroupsFlightTimeout)
		defer cancel()
		return a.fetchReleaseGroupPages(fctx, mbid)
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case res := <-ch:
		rgs, _ := res.Val.([]mbReleaseGroup)
		return rgs, res.Err
	}
}

func (a *MusicBrainzAdapter) fetchReleaseGroupPages(ctx context.Context, mbid string) ([]mbReleaseGroup, error) {
	fetched := 0
	all, err := providers.FetchPaged(mbMaxReleaseGroupPages,
		func(page int) ([]mbReleaseGroup, bool, error) {
			u := fmt.Sprintf(
				musicbrainzAPIBaseURL+"/release-group?artist=%s&type=album%%7Cep%%7Csingle&fmt=json&limit=100&offset=%d",
				url.QueryEscape(mbid), page*100)

			var body mbReleaseGroupResponse
			if err := a.getJSON(ctx, u, &body); err != nil {
				return nil, false, err
			}
			fetched += len(body.ReleaseGroups)
			more := len(body.ReleaseGroups) != 0 && fetched < body.ReleaseGroupCount
			return body.ReleaseGroups, more, nil
		},
		func(page int, err error) {
			slog.WarnContext(ctx, "mb.release_groups_page_failed",
				"provider", domain.ProviderMusicBrainz.String(), "mbid", mbid, "page", page, logging.KeyError, redact.Secrets(err.Error()))
		})
	if err != nil {
		return all, err
	}
	a.releaseMemo.Put(mbid, all)
	return all, nil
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
