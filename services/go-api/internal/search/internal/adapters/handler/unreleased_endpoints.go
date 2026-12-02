package handler

import (
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/search/internal/ports"
	"altune/go-api/internal/search/internal/service"
	"altune/go-api/internal/shared/httpserver"
	"altune/go-api/internal/shared/requestuser"
	"context"
	"net/http"
)

func unreleasedSearchToDTO(hits []ports.UnreleasedHit) UnreleasedSearchResponseDTO {
	items := make([]UnreleasedSearchItemDTO, len(hits))
	for i, hit := range hits {
		items[i] = UnreleasedSearchItemDTO{
			UnreleasedItemDTO: unreleasedSongToDTO(hit.Song),
			Artist:            UnreleasedArtistDTO{Provider: hit.Artist.Provider.String(), ExternalID: domain.ProviderExternalID(hit.Artist.ExternalID), Name: hit.ArtistName},
		}
	}
	return UnreleasedSearchResponseDTO{Items: items}
}

func (h *DiscoveryHandler) handleUnreleasedSearch(w http.ResponseWriter, r *http.Request) {
	query, ok := textParam(w, r, "q")
	if !ok {
		return
	}
	hits, err := h.unreleasedSvc.Search(r.Context(), query)
	if err != nil {
		handleError(w, r, err)
		return
	}
	dto := unreleasedSearchToDTO(hits)
	h.stampOwnership(r.Context(), requestuser.UserID(r), searchOwnableItems(dto.Items))
	httpserver.WriteJSON(w, http.StatusOK, dto)
}

func searchOwnableItems(items []UnreleasedSearchItemDTO) []ownable {
	var out []ownable
	for i := range items {
		out = append(out, ownableSongItems(items[i].Artist.Name, &items[i].UnreleasedItemDTO)...)
	}
	return out
}

func unreleasedToDTO(found service.Lookup) UnreleasedResponseDTO {
	items := make([]UnreleasedItemDTO, len(found.Songs))
	for i, s := range found.Songs {
		items[i] = unreleasedSongToDTO(s)
	}
	return UnreleasedResponseDTO{Items: items, Pending: found.Pending}
}

func unreleasedSongToDTO(s domain.UnreleasedSong) UnreleasedItemDTO {
	return UnreleasedItemDTO{
		BestVersionTitle: ownedTitle(s),
		GeniusID:         nonZero(s.GeniusID),
		Title:            s.Title,
		CoverURL:         nonEmpty(s.CoverURL),
		GeniusURL:        nonEmpty(s.GeniusURL),
		ReleaseDate:      nonEmpty(s.ReleaseDate),
		HasMedia:         s.HasMedia,
		Quality:          nonEmpty(s.Quality),
		QualityRank:      s.QualityRank(),
		TrackerKey:       nonEmpty(s.TrackerKey),
		OffStreaming:     s.OffStreaming,
		OpenURL:          nonEmpty(s.OpenURL),
		OpenHost:         nonEmpty(s.OpenHost),
		Versions:         versionDTOs(s.Versions),
		AudioLinks:       audioLinkDTOs(s.AudioLinks),
		Extras:           ExtrasDTO{},
	}
}

func audioLinkDTOs(links []domain.AudioLink) []AudioLinkDTO {
	out := make([]AudioLinkDTO, len(links))
	for i, l := range links {
		out[i] = AudioLinkDTO{Provider: string(l.Provider), ExternalID: l.ExternalID, URL: l.URL}
	}
	return out
}

func omitEmptyLinks(links []domain.AudioLink) []AudioLinkDTO {
	if len(links) == 0 {
		return nil
	}
	return audioLinkDTOs(links)
}

func ownedTitle(s domain.UnreleasedSong) string {
	if len(s.Versions) == 0 {
		return s.Title
	}
	return s.BestVersion().Title
}

func versionDTOs(versions []domain.UnreleasedVersion) []UnreleasedVersionDTO {
	out := make([]UnreleasedVersionDTO, len(versions))
	for i, v := range versions {
		out[i] = UnreleasedVersionDTO{
			Title:      v.Title,
			Label:      v.Label,
			Quality:    v.Quality,
			AudioLinks: omitEmptyLinks(v.AudioLinks),
			OpenURL:    v.OpenURL,
			OpenHost:   v.OpenHost,
			Extras:     ExtrasDTO{},
		}
	}
	return out
}

func unreleasedOwnableItems(artistName string, items []UnreleasedItemDTO) []ownable {
	var out []ownable
	for i := range items {
		out = append(out, ownableSongItems(artistName, &items[i])...)
	}
	return out
}

func ownableSongItems(artistName string, item *UnreleasedItemDTO) []ownable {
	track := domain.ResultKindTrack.String()
	out := []ownable{{
		item: service.OwnableItem{Kind: track, Title: item.BestVersionTitle, Artist: artistName, Extras: &item.extras},
		seal: func() { item.Extras = extrasToDTO(item.extras) },
	}}
	for j := range item.Versions {
		v := &item.Versions[j]
		out = append(out, ownable{
			item: service.OwnableItem{Kind: track, Title: v.Title, Artist: artistName, Extras: &v.extras},
			seal: func() { v.Extras = extrasToDTO(v.extras) },
		})
	}
	return out
}

func (h *DiscoveryHandler) writeUnreleased(w http.ResponseWriter, r *http.Request, artistName string, found service.Lookup) {
	dto := unreleasedToDTO(found)
	h.stampOwnership(r.Context(), requestuser.UserID(r), unreleasedOwnableItems(artistName, dto.Items))
	httpserver.WriteJSON(w, http.StatusOK, dto)
}

func nonZero[T ~int](n T) *T {
	if n == 0 {
		return nil
	}
	return &n
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (h *DiscoveryHandler) handleArtistUnreleased(w http.ResponseWriter, r *http.Request) {
	withProvider(w, r,
		func(ctx context.Context, pn domain.ProviderName, provider, externalID string) {
			name, ok := textParam(w, r, "name")
			if !ok {
				return
			}
			found, err := h.unreleasedSvc.Lookup(ctx, pn, externalID, name, knownIDsParam(r))
			if err != nil {
				failContentFetch(w, r, err, "get artist unreleased failed", provider, externalID)
				return
			}
			h.writeUnreleased(w, r, name, found)
		})
}
