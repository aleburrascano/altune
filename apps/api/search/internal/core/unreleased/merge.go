package unreleased

import (
	"altune/api/search/internal/core"
	"altune/api/shared/music"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

const (
	starMark      = "ǂ"
	minKeyLetters = 6
)

var nonTrackSuffixes = []string{"setlist", "set list", "tracklist", "track list", "tour dates", "tour outfits"}

func Merge(genius, sheets []Song) []Song {
	genius, demos := splitDemos(genius)
	merged := joinDemoVersions(mergeSheets(genius, sheets), demos)
	kept := make([]Song, 0, len(merged))
	for _, s := range merged {
		if !isNonTrackPage(s) {
			kept = append(kept, s)
		}
	}
	return kept
}

func splitDemos(songs []Song) (others, demos []Song) {
	others = make([]Song, 0, len(songs))
	for _, s := range songs {
		if demoBaseKey(s.Title) == "" {
			others = append(others, s)
			continue
		}
		demos = append(demos, s)
	}
	return others, demos
}

func joinDemoVersions(merged, demos []Song) []Song {
	slotOf := make(map[string]int, len(merged))
	for i := len(merged) - 1; i >= 0; i-- {
		slotOf[core.TitleKey(merged[i].Title)] = i
	}
	for _, demo := range demos {
		i, ok := slotOf[demoBaseKey(demo.Title)]
		if !ok {
			slotOf[core.TitleKey(demo.Title)] = len(merged)
			merged = append(merged, demo)
			continue
		}
		merged[i] = withDemoVersion(merged[i], demo)
	}
	return merged
}

func withDemoVersion(song, demo Song) Song {
	versions := slices.Clone(song.Versions)
	if len(versions) == 0 {
		versions = []Version{song.BestVersion()}
	}
	_, label := music.BaseTitle(demo.Title)
	versions = append(versions, Version{Title: demo.Title, Label: label, Quality: demo.Quality, AudioLinks: demo.AudioLinks, OpenURL: demo.OpenURL, OpenHost: demo.OpenHost})
	song.Versions = versions
	song.HasMedia = song.HasMedia || demo.HasMedia
	return song.withBestVersion()
}

func mergeSheets(genius, sheets []Song) []Song {
	merged := slices.Clone(genius)
	exact, byBase := titleSlots(merged)
	for _, sheet := range sheets {
		sheet = sheet.filledFromBestVersion()
		key := core.TitleKey(sheet.Title)
		if slots := exact[key]; len(slots) > 0 {
			for _, i := range slots {
				merged[i] = withSheet(merged[i], sheet)
			}
			continue
		}
		if i, ok := soleBaseMatch(byBase, sheet.Title); ok {
			merged[i] = withSheet(merged[i], sheet)
			continue
		}
		if i, ok := soleLooseMatch(merged[:len(genius)], sheet.Title); ok {
			merged[i] = withSheet(merged[i], sheet)
			continue
		}
		exact[key] = []int{len(merged)}
		merged = append(merged, sheet)
	}
	return merged
}

func titleSlots(songs []Song) (exact, byBase map[string][]int) {
	exact = make(map[string][]int, len(songs))
	byBase = make(map[string][]int, len(songs))
	for i, s := range songs {
		exact[core.TitleKey(s.Title)] = append(exact[core.TitleKey(s.Title)], i)
		if base := labelFreeBaseKey(s.Title); base != "" {
			byBase[base] = append(byBase[base], i)
		}
	}
	return exact, byBase
}

func soleBaseMatch(byBase map[string][]int, title string) (int, bool) {
	base := labelFreeBaseKey(title)
	slots := byBase[base]
	if base == "" || len(slots) != 1 {
		return 0, false
	}
	delete(byBase, base)
	return slots[0], true
}

func soleLooseMatch(genius []Song, title string) (int, bool) {
	wanted, _, ok := looseBase(title)
	if !ok {
		return 0, false
	}
	for _, alike := range []func(a, b string) bool{wildcardMatch, nearMatch} {
		var found []int
		for i, s := range genius {
			if base, label, ok := looseBase(s.Title); ok && label == "" && alike(base, wanted) {
				found = append(found, i)
			}
		}
		if len(found) > 0 {
			return found[0], len(found) == 1
		}
	}
	return 0, false
}

func withSheet(song, sheet Song) Song {
	if sheet.Quality != "" {
		song.Quality = sheet.Quality
	}
	song.Sheet = true
	if len(song.Versions) == 0 {
		song.Versions = sheet.Versions
	}
	song.OffStreaming = song.OffStreaming || sheet.OffStreaming
	song.AudioLinks = appendNewLinks(slices.Clone(song.AudioLinks), sheet.AudioLinks)
	song.HasMedia = song.HasMedia || sheet.HasMedia || len(song.AudioLinks) > 0
	if song.OpenURL == "" {
		song.OpenURL, song.OpenHost = sheet.OpenURL, sheet.OpenHost
	}
	return song
}

func isNonTrackPage(s Song) bool {
	if s.Genius == 0 || s.Sheet || len(s.AudioLinks) > 0 || s.OpenURL != "" {
		return false
	}
	stripped := strings.ToLower(strings.TrimSpace(bracketedTagRe.ReplaceAllString(s.Title, " ")))
	for _, suffix := range nonTrackSuffixes {
		if strings.HasSuffix(stripped, suffix) {
			return true
		}
	}
	return false
}

func labelFreeBaseKey(title string) string {
	if len(music.RecordingLabels(title)) > 0 {
		return ""
	}
	return baseKey(title)
}

func demoBaseKey(title string) string {
	base, label := music.BaseTitle(title)
	isDemo := label == "Voice Memo" || label == "Demo" || strings.HasPrefix(label, "Demo ")
	if !isDemo || len(music.RecordingLabels(base)) > 0 {
		return ""
	}
	return core.TitleKey(base)
}

func looseBase(title string) (base, versionLabel string, ok bool) {
	base, versionLabel = music.BaseTitle(title)
	return base, versionLabel, len(music.RecordingLabels(title)) == 0
}

func wildcardMatch(a, b string) bool {
	coreA, labelsA, _ := strings.Cut(core.TitleKeyWithStar(a, starMark), "|")
	coreB, labelsB, _ := strings.Cut(core.TitleKeyWithStar(b, starMark), "|")
	pattern, text := coreA, coreB
	if !strings.Contains(pattern, starMark) {
		pattern, text = coreB, coreA
	}
	if labelsA != labelsB || !strings.Contains(pattern, starMark) || strings.Contains(text, starMark) {
		return false
	}
	if letterCount(strings.ReplaceAll(pattern, starMark, "")) < minKeyLetters || letterCount(text) < minKeyLetters {
		return false
	}
	quoted := strings.ReplaceAll(regexp.QuoteMeta(pattern), starMark, `\p{L}+`)
	return regexp.MustCompile("^" + quoted + "$").MatchString(text)
}

func nearMatch(a, b string) bool {
	coreA, labelsA, _ := strings.Cut(core.TitleKey(a), "|")
	coreB, labelsB, _ := strings.Cut(core.TitleKey(b), "|")
	if labelsA != labelsB || letterCount(coreA) < minKeyLetters || letterCount(coreB) < minKeyLetters {
		return false
	}
	runesA, runesB := []rune(coreA), []rune(coreB)
	if len(runesA) != len(runesB) {
		return false
	}
	differing := 0
	for i := range runesA {
		if runesA[i] != runesB[i] {
			differing++
		}
	}
	return differing == 1
}

func letterCount(s string) int {
	count := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			count++
		}
	}
	return count
}
