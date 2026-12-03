package service

import (
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/shared/logging"
	"altune/go-api/internal/shared/music"
	"context"
	"errors"
	"log/slog"
	"slices"
)

type NoTrackers struct{}

func (NoTrackers) ArtistSongs(context.Context, string) ([]domain.UnreleasedSong, error) {
	return nil, domain.ErrSourceNotConfigured
}

type sourceResult struct {
	songs    []domain.UnreleasedSong
	complete bool
	err      error
	used     bool
}

func (r sourceResult) answered() bool { return r.used && r.err == nil }

func (s *UnreleasedService) trackerResult(ctx context.Context, artistName string, catalogTitles []string) sourceResult {
	songs, err := s.trackers.ArtistSongs(ctx, artistName)
	if errors.Is(err, domain.ErrSourceNotConfigured) {
		return sourceResult{complete: true}
	}
	if errors.Is(err, domain.ErrTrackerPartial) {
		slog.WarnContext(ctx, "trackers.partial", logging.KeyError, err)
		return sourceResult{songs: withoutReleasedVersions(songs, catalogTitles), used: true}
	}
	if err != nil {
		slog.WarnContext(ctx, "trackers.fetch_failed", logging.KeyError, err)
		return sourceResult{used: true, err: err}
	}
	return sourceResult{songs: withoutReleasedVersions(songs, catalogTitles), complete: true, used: true}
}

func (s *UnreleasedService) geniusResult(ctx context.Context, artistName string, catalogTitles []string) sourceResult {
	artistID, found, err := s.genius.FindArtistID(ctx, artistName, catalogTitles)
	if errors.Is(err, domain.ErrSourceNotConfigured) {
		return sourceResult{}
	}
	if err != nil {
		slog.WarnContext(ctx, "unreleased.genius_failed", logging.KeyError, err)
		return sourceResult{used: true, err: err}
	}
	if !found {
		return sourceResult{songs: []domain.UnreleasedSong{}, complete: true, used: true}
	}
	songs, complete, err := s.unreleasedSongs(ctx, artistID, catalogTitles)
	return sourceResult{songs: songs, complete: complete, used: true, err: err}
}

type combinedSources struct {
	songs          []domain.UnreleasedSong
	complete       bool
	nonSongDropped int
}

func combineSources(genius, trackers sourceResult) (combinedSources, error) {
	if !genius.answered() && !trackers.answered() {
		return combinedSources{}, errors.Join(genius.err, trackers.err)
	}
	complete := genius.complete && trackers.complete && genius.err == nil && trackers.err == nil
	songs, dropped := withoutNonTrackPages(mergeTrackerSongs(genius.songs, trackers.songs))
	return combinedSources{songs: songs, complete: complete, nonSongDropped: dropped}, nil
}

func mergeTrackerSongs(genius, trackers []domain.UnreleasedSong) []domain.UnreleasedSong {
	genius, demos := splitDemos(genius)
	merged := mergeTrackerFiles(genius, trackers)
	return joinDemoVersions(merged, demos)
}

func splitDemos(songs []domain.UnreleasedSong) (others, demos []domain.UnreleasedSong) {
	others = make([]domain.UnreleasedSong, 0, len(songs))
	for _, song := range songs {
		if demoBaseKey(song.Title) == "" {
			others = append(others, song)
			continue
		}
		demos = append(demos, song)
	}
	return others, demos
}

func joinDemoVersions(merged, demos []domain.UnreleasedSong) []domain.UnreleasedSong {
	slotOf := make(map[string]int, len(merged))
	for i := len(merged) - 1; i >= 0; i-- {
		slotOf[titleKey(merged[i].Title)] = i
	}
	for _, demo := range demos {
		i, ok := slotOf[demoBaseKey(demo.Title)]
		if !ok {
			slotOf[titleKey(demo.Title)] = len(merged)
			merged = append(merged, demo)
			continue
		}
		merged[i] = withDemoVersion(merged[i], demo)
	}
	return merged
}

func withDemoVersion(song, demo domain.UnreleasedSong) domain.UnreleasedSong {
	versions := slices.Clone(song.Versions)
	if len(versions) == 0 {
		versions = []domain.UnreleasedVersion{{Title: song.Title, Quality: song.Quality, AudioLinks: song.AudioLinks, OpenURL: song.OpenURL, OpenHost: song.OpenHost}}
	}
	_, label := music.BaseTitle(demo.Title)
	versions = append(versions, domain.UnreleasedVersion{Title: demo.Title, Label: label, Quality: demo.Quality, AudioLinks: demo.AudioLinks, OpenURL: demo.OpenURL, OpenHost: demo.OpenHost})
	song.Versions = versions
	song.ApplyBestVersion()
	return song
}

func mergeTrackerFiles(genius, trackers []domain.UnreleasedSong) []domain.UnreleasedSong {
	merged := append([]domain.UnreleasedSong{}, genius...)
	exact, byBase := titleSlots(merged)
	for _, tracked := range trackers {
		key := titleKey(tracked.Title)
		if slots := exact[key]; len(slots) > 0 {
			for _, i := range slots {
				merged[i] = withTrackerFile(merged[i], tracked)
			}
			continue
		}
		if i, ok := soleBaseMatch(byBase, tracked.Title); ok {
			merged[i] = withTrackerFile(merged[i], tracked)
			continue
		}
		if i, ok := soleLooseMatch(merged[:len(genius)], tracked.Title); ok {
			merged[i] = withTrackerFile(merged[i], tracked)
			continue
		}
		exact[key] = []int{len(merged)}
		merged = append(merged, tracked)
	}
	return merged
}

func titleSlots(songs []domain.UnreleasedSong) (exact, byBase map[string][]int) {
	exact = make(map[string][]int, len(songs))
	byBase = make(map[string][]int, len(songs))
	for i, song := range songs {
		exact[titleKey(song.Title)] = append(exact[titleKey(song.Title)], i)
		if base := baseKey(song.Title); base != "" {
			byBase[base] = append(byBase[base], i)
		}
	}
	return exact, byBase
}

func soleBaseMatch(byBase map[string][]int, trackerTitle string) (int, bool) {
	base := baseKey(trackerTitle)
	slots := byBase[base]
	if base == "" || len(slots) != 1 {
		return 0, false
	}
	delete(byBase, base)
	return slots[0], true
}

func soleLooseMatch(genius []domain.UnreleasedSong, trackerTitle string) (int, bool) {
	tracked, _, trackerOK := looseBase(trackerTitle)
	if !trackerOK {
		return 0, false
	}
	for _, alike := range []func(a, b string) bool{wildcardMatch, nearMatch} {
		var found []int
		for i, song := range genius {
			if base, label, ok := looseBase(song.Title); ok && label == "" && alike(base, tracked) {
				found = append(found, i)
			}
		}
		if len(found) > 0 {
			return found[0], len(found) == 1
		}
	}
	return 0, false
}

func withTrackerFile(song, tracked domain.UnreleasedSong) domain.UnreleasedSong {
	if tracked.Quality != "" {
		song.Quality = tracked.Quality
	}
	song.TrackerKey = tracked.TrackerKey
	if len(song.Versions) == 0 {
		song.Versions = tracked.Versions
	}
	song.OffStreaming = song.OffStreaming || tracked.OffStreaming
	song.AudioLinks = appendNewLinks(slices.Clone(song.AudioLinks), tracked.AudioLinks)
	if len(song.AudioLinks) > 0 {
		hasMedia := true
		song.HasMedia = &hasMedia
	}
	if song.OpenURL == "" {
		song.OpenURL, song.OpenHost = tracked.OpenURL, tracked.OpenHost
	}
	return song
}

func withoutReleasedVersions(songs []domain.UnreleasedSong, catalogTitles []string) []domain.UnreleasedSong {
	released := make(map[string]struct{}, len(catalogTitles))
	for _, title := range catalogTitles {
		released[titleKey(title)] = struct{}{}
	}
	kept := make([]domain.UnreleasedSong, 0, len(songs))
	for _, song := range songs {
		if song, ok := unreleasedRemainder(song, released); ok {
			kept = append(kept, song)
		}
	}
	return kept
}

func unreleasedRemainder(song domain.UnreleasedSong, released map[string]struct{}) (domain.UnreleasedSong, bool) {
	if len(song.Versions) > 0 {
		return withoutReleasedCopies(song, released)
	}
	_, isReleased := released[titleKey(song.Title)]
	return song, !isReleased
}

func withoutReleasedCopies(song domain.UnreleasedSong, released map[string]struct{}) (domain.UnreleasedSong, bool) {
	versions := make([]domain.UnreleasedVersion, 0, len(song.Versions))
	for _, version := range song.Versions {
		_, isReleased := released[titleKey(version.Title)]
		if version.Label == "" && isReleased {
			continue
		}
		versions = append(versions, version)
	}
	if len(versions) == 0 {
		return song, false
	}
	if len(versions) != len(song.Versions) {
		song.Versions = versions
		song.ApplyBestVersion()
	}
	return song, true
}

func appendNewLinks(have, more []domain.AudioLink) []domain.AudioLink {
	for _, link := range more {
		if !slices.Contains(have, link) {
			have = append(have, link)
		}
	}
	return have
}
