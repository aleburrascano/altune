package shell

import (
	"altune/api/search/internal/core"
	"altune/api/shared/music"
	"context"
	"errors"
	"slices"
)

type NoTrackers struct{}

func (NoTrackers) ArtistSongs(context.Context, string) ([]core.UnreleasedSong, error) {
	return nil, core.ErrSourceNotConfigured
}

type sourceResult struct {
	songs    []core.UnreleasedSong
	complete bool
	err      error
	used     bool
}

func (r sourceResult) answered() bool { return r.used && r.err == nil }

type combinedSources struct {
	songs          []core.UnreleasedSong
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

func mergeTrackerSongs(genius, trackers []core.UnreleasedSong) []core.UnreleasedSong {
	genius, demos := splitDemos(genius)
	merged := mergeTrackerFiles(genius, trackers)
	return joinDemoVersions(merged, demos)
}

func splitDemos(songs []core.UnreleasedSong) (others, demos []core.UnreleasedSong) {
	others = make([]core.UnreleasedSong, 0, len(songs))
	for _, song := range songs {
		if demoBaseKey(song.Title) == "" {
			others = append(others, song)
			continue
		}
		demos = append(demos, song)
	}
	return others, demos
}

func joinDemoVersions(merged, demos []core.UnreleasedSong) []core.UnreleasedSong {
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

func withDemoVersion(song, demo core.UnreleasedSong) core.UnreleasedSong {
	versions := slices.Clone(song.Versions)
	if len(versions) == 0 {
		versions = []core.UnreleasedVersion{{Title: song.Title, Quality: song.Quality, AudioLinks: song.AudioLinks, OpenURL: song.OpenURL, OpenHost: song.OpenHost}}
	}
	_, label := music.BaseTitle(demo.Title)
	versions = append(versions, core.UnreleasedVersion{Title: demo.Title, Label: label, Quality: demo.Quality, AudioLinks: demo.AudioLinks, OpenURL: demo.OpenURL, OpenHost: demo.OpenHost})
	song.Versions = versions
	song.ApplyBestVersion()
	return song
}

func mergeTrackerFiles(genius, trackers []core.UnreleasedSong) []core.UnreleasedSong {
	merged := append([]core.UnreleasedSong{}, genius...)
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

func titleSlots(songs []core.UnreleasedSong) (exact, byBase map[string][]int) {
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

func soleLooseMatch(genius []core.UnreleasedSong, trackerTitle string) (int, bool) {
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

func withTrackerFile(song, tracked core.UnreleasedSong) core.UnreleasedSong {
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

func withoutReleasedVersions(songs []core.UnreleasedSong, catalogTitles []string) []core.UnreleasedSong {
	released := make(map[string]struct{}, len(catalogTitles))
	for _, title := range catalogTitles {
		released[titleKey(title)] = struct{}{}
	}
	kept := make([]core.UnreleasedSong, 0, len(songs))
	for _, song := range songs {
		if song, ok := unreleasedRemainder(song, released); ok {
			kept = append(kept, song)
		}
	}
	return kept
}

func unreleasedRemainder(song core.UnreleasedSong, released map[string]struct{}) (core.UnreleasedSong, bool) {
	if len(song.Versions) > 0 {
		return withoutReleasedCopies(song, released)
	}
	_, isReleased := released[titleKey(song.Title)]
	return song, !isReleased
}

func withoutReleasedCopies(song core.UnreleasedSong, released map[string]struct{}) (core.UnreleasedSong, bool) {
	versions := make([]core.UnreleasedVersion, 0, len(song.Versions))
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

func appendNewLinks(have, more []core.AudioLink) []core.AudioLink {
	for _, link := range more {
		if !slices.Contains(have, link) {
			have = append(have, link)
		}
	}
	return have
}
