package domain

import (
	"altune/api/shared/ids"
	"fmt"
	"strings"
	"time"
)

type PlaylistId struct{ ids.EntityId }

type PlaylistSort int

const (
	PlaylistSortRecent PlaylistSort = iota
	PlaylistSortAlphabetical
)

func ParsePlaylistSort(s string) (PlaylistSort, error) {
	switch strings.TrimSpace(s) {
	case "", "recent":
		return PlaylistSortRecent, nil
	case "az":
		return PlaylistSortAlphabetical, nil
	}
	return PlaylistSortRecent, NewValidationError("unknown playlist sort: " + s)
}

func ParsePlaylistId(s string) (PlaylistId, error) {
	id, err := ids.ParseEntityId(s)
	if err != nil {
		return PlaylistId{}, fmt.Errorf("parse playlist id: %w", err)
	}
	return PlaylistId{id}, nil
}

func PlaylistIdFromUUID(id [16]byte) PlaylistId {
	return PlaylistId{ids.EntityIdFromBytes(id)}
}

type PlaylistTrack struct {
	TrackId  TrackId
	Position int
}

const PreviewArtworkLimit = 4

const MaxPlaylistTracks = MaxLibraryPageSize

func RequirePlaylistWithinCap(total int) error {
	if total > MaxPlaylistTracks {
		return ErrPlaylistFull
	}
	return nil
}

type Playlist struct {
	ID        PlaylistId
	UserId    ids.UserId
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
	Tracks    []PlaylistTrack
}

type PlaylistSummary struct {
	TrackCount         int
	PreviewArtworkURLs []string
}

type PlaylistWithSummary struct {
	Playlist *Playlist
	Summary  PlaylistSummary
}

func NewPlaylist(userId ids.UserId, name string, now time.Time, source ids.Source) (*Playlist, error) {
	if source == nil {
		return nil, ErrIDSourceRequired
	}
	name, err := validatePlaylistName(name)
	if err != nil {
		return nil, err
	}
	stamp := now.UTC().Round(time.Microsecond)
	return &Playlist{
		ID:        PlaylistId{source.NewEntityId()},
		UserId:    userId,
		Name:      name,
		CreatedAt: stamp,
		UpdatedAt: stamp,
		Tracks:    nil,
	}, nil
}

func (p *Playlist) Rename(name string, now time.Time) error {
	name, err := validatePlaylistName(name)
	if err != nil {
		return err
	}
	p.Name = name
	p.UpdatedAt = now.UTC()
	return nil
}

type PlaylistHolding struct {
	count   int
	members map[TrackId]bool
}

func NewPlaylistHolding(count int, members []TrackId) PlaylistHolding {
	held := make(map[TrackId]bool, len(members))
	for _, id := range members {
		held[id] = true
	}
	return PlaylistHolding{count: count, members: held}
}

func (h *PlaylistHolding) Count() int { return h.count }

func (h *PlaylistHolding) Admit(trackId TrackId) error {
	if h.members[trackId] {
		return ErrTrackAlreadyInPlaylist
	}
	if err := RequirePlaylistWithinCap(h.count + 1); err != nil {
		return err
	}
	if h.members == nil {
		h.members = make(map[TrackId]bool)
	}
	h.members[trackId] = true
	h.count++
	return nil
}

func (p *Playlist) holdingFor(trackId TrackId) PlaylistHolding {
	for _, t := range p.Tracks {
		if t.TrackId == trackId {
			return NewPlaylistHolding(len(p.Tracks), []TrackId{trackId})
		}
	}
	return NewPlaylistHolding(len(p.Tracks), nil)
}

func (p *Playlist) AddTrack(trackId TrackId, now time.Time) error {
	holding := p.holdingFor(trackId)
	if err := holding.Admit(trackId); err != nil {
		return err
	}
	p.Tracks = append(p.Tracks, PlaylistTrack{
		TrackId:  trackId,
		Position: len(p.Tracks),
	})
	p.UpdatedAt = now.UTC()
	return nil
}

func (p *Playlist) RemoveTrack(trackId TrackId, now time.Time) bool {
	idx := -1
	for i, t := range p.Tracks {
		if t.TrackId == trackId {
			idx = i
			break
		}
	}
	if idx == -1 {
		return false
	}
	p.Tracks = append(p.Tracks[:idx], p.Tracks[idx+1:]...)
	for i := idx; i < len(p.Tracks); i++ {
		p.Tracks[i].Position = i
	}
	p.UpdatedAt = now.UTC()
	return true
}

func (p *Playlist) Reorder(trackIds []TrackId, now time.Time) error {
	if len(trackIds) != len(p.Tracks) {
		return NewValidationError("track list length mismatch")
	}

	existing := make(map[TrackId]bool)
	for _, t := range p.Tracks {
		existing[t.TrackId] = true
	}
	seen := make(map[TrackId]bool)
	for _, id := range trackIds {
		if !existing[id] {
			return NewValidationError("unknown track in reorder list")
		}
		if seen[id] {
			return NewValidationError("duplicate track in reorder list")
		}
		seen[id] = true
	}

	newTracks := make([]PlaylistTrack, len(trackIds))
	for i, id := range trackIds {
		newTracks[i] = PlaylistTrack{TrackId: id, Position: i}
	}
	p.Tracks = newTracks
	p.UpdatedAt = now.UTC()
	return nil
}

func validatePlaylistName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", NewValidationError("playlist name required")
	}
	if err := ValidateText(name, "playlist name"); err != nil {
		return "", err
	}
	if len(name) > 100 {
		return "", NewValidationError("playlist name exceeds 100 characters")
	}
	return name, nil
}

func PreviewArtworkURLs(tracks []*Track) []string {
	urls := []string{}
	seen := make(map[string]bool)
	for _, t := range tracks {
		if t.artworkURL != nil && !seen[*t.artworkURL] && len(urls) < PreviewArtworkLimit {
			urls = append(urls, *t.artworkURL)
			seen[*t.artworkURL] = true
		}
	}
	return urls
}
