package core

import (
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"crypto/sha256"
	"encoding/hex"
	"path"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

type AudioRefParts struct {
	UserID ids.UserId
	Artist string
	Album  string
	Title  string
}

func StagedReplace(canonical AudioRef, attemptID string) AudioRef {
	base, ext := splitExt(canonical)
	return AudioRef(base + ".replace-" + attemptID + ext)
}

func TrackScoped(canonical AudioRef, trackID ids.TrackId) AudioRef {
	base, ext := splitExt(canonical)
	return AudioRef(base + "." + trackID.String() + ext)
}

func splitExt(ref AudioRef) (base, ext string) {
	ext = path.Ext(string(ref))
	return strings.TrimSuffix(string(ref), ext), ext
}

func NewAudioRef(names AudioRefParts, tempPath string) AudioRef {
	return build(names, tempPath, normalizePathComponent)
}

func LegacyAudioRef(names AudioRefParts, tempPath string) AudioRef {
	return build(names, tempPath, sanitizePathComponent)
}

func build(names AudioRefParts, tempPath string, segment func(string) string) AudioRef {
	artist := segment(names.Artist)
	album := names.Album
	if album == "" {
		album = "Unknown Album"
	}
	album = segment(album)
	title := segment(names.Title)

	ext := filepath.Ext(tempPath)
	if ext == "" {
		ext = ".mp3"
	}
	return AudioRef(strings.Join([]string{names.UserID.String(), artist, album, title + ext}, "/"))
}

func normalizePathComponent(s string) string {
	normalized := sanitizePathComponent(music.NormalizeWords(s))
	if normalized != "Unknown" || strings.TrimSpace(s) == "" {
		return normalized
	}
	sum := sha256.Sum256([]byte(s))
	return "Unknown-" + hex.EncodeToString(sum[:4])
}

func sanitizePathComponent(s string) string {
	return capSegmentBytes(sanitizePathComponentUncapped(s))
}

func sanitizePathComponentUncapped(s string) string {
	if s == "" {
		return "Unknown"
	}
	forbidden := `<>:"/\|?*;`
	var b strings.Builder
	for _, r := range s {
		if !strings.ContainsRune(forbidden, r) && (unicode.IsSpace(r) || !unicode.IsControl(r)) {
			b.WriteRune(r)
		}
	}
	result := strings.Join(strings.Fields(b.String()), " ")
	if result == "" {
		return "Unknown"
	}
	if strings.Trim(result, ".") == "" {
		return "Unknown"
	}
	return result
}

const (
	maxSegmentBytes = 120
	segmentHashLen  = 8
)

func capSegmentBytes(s string) string {
	if len(s) <= maxSegmentBytes {
		return s
	}
	sum := sha256.Sum256([]byte(s))
	suffix := "-" + hex.EncodeToString(sum[:])[:segmentHashLen]
	cut := maxSegmentBytes - len(suffix)
	for !utf8.ValidString(s[:cut]) {
		cut--
	}
	return s[:cut] + suffix
}
