package domain

import (
	"fmt"
	"strings"
)

type SourceKind string

const (
	SourceKindLibrary  SourceKind = "library"
	SourceKindPlaylist SourceKind = "playlist"
	SourceKindSearch   SourceKind = "search"
)

type PlaylistID string

type QueueSource struct {
	Kind       SourceKind
	PlaylistId PlaylistID
	Name       string
	Query      string
}

func (s QueueSource) IsZero() bool {
	return s.Kind == ""
}

func (s QueueSource) hasKnownKind() bool {
	switch s.Kind {
	case SourceKindLibrary, SourceKindPlaylist, SourceKindSearch:
		return true
	}
	return false
}

func (s QueueSource) namesItsSubject() bool {
	return s.Kind != SourceKindPlaylist || s.PlaylistId != ""
}

func (s QueueSource) normalized() QueueSource {
	if s.namesItsSubject() {
		return s
	}
	return QueueSource{}
}

func (s QueueSource) String() string {
	switch s.Kind {
	case SourceKindPlaylist:
		return string(SourceKindPlaylist) + ":" + escape(string(s.PlaylistId)) + ":" + escape(s.Name)
	case SourceKindSearch:
		if s.Query == "" {
			return string(SourceKindSearch)
		}
		return string(SourceKindSearch) + ":" + escape(s.Query)
	case SourceKindLibrary:
		return string(SourceKindLibrary)
	}
	return ""
}

func ParseQueueSource(sourceId SourceID) QueueSource {
	return decodeQueueSource(sourceId).normalized()
}

func decodeQueueSource(sourceId SourceID) QueueSource {
	if rest, found := strings.CutPrefix(string(sourceId), string(SourceKindPlaylist)+":"); found {
		return decodePlaylistSource(rest)
	}
	if rest, found := strings.CutPrefix(string(sourceId), string(SourceKindSearch)+":"); found {
		return decodeSearchSource(rest)
	}
	return decodeKindOnlySource(sourceId)
}

func decodePlaylistSource(rest string) QueueSource {
	rawId, rawName, _ := strings.Cut(rest, ":")
	playlistId, idDecoded := unescape(rawId)
	name, nameDecoded := unescape(rawName)
	if !idDecoded || !nameDecoded {
		return QueueSource{}
	}
	return QueueSource{Kind: SourceKindPlaylist, PlaylistId: PlaylistID(playlistId), Name: name}
}

func decodeSearchSource(rest string) QueueSource {
	query, decoded := unescape(rest)
	if !decoded {
		return QueueSource{}
	}
	return QueueSource{Kind: SourceKindSearch, Query: query}
}

func decodeKindOnlySource(sourceId SourceID) QueueSource {
	switch string(sourceId) {
	case string(SourceKindLibrary):
		return QueueSource{Kind: SourceKindLibrary}
	case string(SourceKindSearch):
		return QueueSource{Kind: SourceKindSearch}
	}
	return QueueSource{}
}

func FormatQueueSource(source QueueSource, fallback SourceID) (SourceID, error) {
	named := source.normalized()
	if named.IsZero() {
		return validatedFallback(fallback)
	}
	if !named.hasKnownKind() {
		return "", UnknownSourceKindError(named.Kind)
	}
	return SourceID(named.String()), nil
}

func UnknownSourceKindError(kind SourceKind) error {
	return newValidationError(KindUnknownSourceKind, fmt.Sprintf("unknown queue source kind: %q", kind))
}

func validatedFallback(fallback SourceID) (SourceID, error) {
	decoded := decodeQueueSource(fallback)
	if fallback != "" && decoded.IsZero() {
		return "", newValidationError(KindUnrecognizedSourceId, fmt.Sprintf("unrecognized legacy source_id: %q", fallback))
	}
	if !decoded.namesItsSubject() {
		return "", nil
	}
	return fallback, nil
}

const (
	upperHex   = "0123456789ABCDEF"
	hexDigits  = "0123456789ABCDEFabcdef"
	unreserved = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_.~"

	lowerHexOffset = len(hexDigits) - len(upperHex)
)

func escape(value string) string {
	var out strings.Builder
	for i := 0; i < len(value); i++ {
		out.WriteString(escapedForm(value[i]))
	}
	return out.String()
}

func escapedForm(c byte) string {
	if strings.IndexByte(unreserved, c) >= 0 {
		return string(c)
	}
	if c == ' ' {
		return "+"
	}
	return string([]byte{'%', upperHex[c>>4], upperHex[c&15]})
}

func unescape(value string) (string, bool) {
	var out strings.Builder
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '+':
			out.WriteByte(' ')
		case '%':
			c, ok := escapedByte(value, i)
			if !ok {
				return "", false
			}
			out.WriteByte(c)
			i += 2
		default:
			out.WriteByte(value[i])
		}
	}
	return out.String(), true
}

func escapedByte(value string, i int) (byte, bool) {
	if i+2 >= len(value) {
		return 0, false
	}
	hi, lo := hexDigit(value[i+1]), hexDigit(value[i+2])
	return byte(hi<<4 | lo), hi >= 0 && lo >= 0
}

func hexDigit(c byte) int {
	d := strings.IndexByte(hexDigits, c)
	if d >= len(upperHex) {
		return d - lowerHexOffset
	}
	return d
}
