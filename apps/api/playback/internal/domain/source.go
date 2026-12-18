package domain

import (
	"fmt"
	"net/url"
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
		return string(SourceKindPlaylist) + ":" + url.QueryEscape(string(s.PlaylistId)) + ":" + url.QueryEscape(s.Name)
	case SourceKindSearch:
		if s.Query == "" {
			return string(SourceKindSearch)
		}
		return string(SourceKindSearch) + ":" + url.QueryEscape(s.Query)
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
		return "", newValidationError(KindUnrecognizedSourceId, "unrecognized legacy source_id")
	}
	if !decoded.namesItsSubject() {
		return "", nil
	}
	return fallback, nil
}

func unescape(value string) (string, bool) {
	decoded, err := url.QueryUnescape(value)
	return decoded, err == nil
}
