package fansheets

import (
	"altune/api/search/internal/core"
	"altune/api/shared/music"
	"strings"
)

type trackerRow struct {
	title        string
	quality      string
	links        []core.AudioLink
	offStreaming bool
	openURL      string
	openHost     string
}

func parseSheet(body []byte) (rows []trackerRow, mapped bool, err error) {
	grid, err := decodeRows(body)
	if err != nil {
		return nil, false, err
	}
	cols, headerAt, mapped := inferColumns(grid)
	if !mapped {
		return nil, false, nil
	}
	for i := headerAt + 1; i < len(grid); i++ {
		if parsed, ok := cols.parseRow(grid[i]); ok {
			rows = append(rows, parsed)
		}
	}
	return rows, true, nil
}

func splitPortion(raw string) (portion, quality string) {
	line := strings.TrimSpace(firstLine(raw))
	if strings.Contains(strings.ToLower(line), "unofficial") {
		return "", ""
	}
	portion, quality, _ = strings.Cut(line, " - ")
	return portion, strings.TrimSpace(quality)
}

func isWholeSong(portion string) bool {
	p := strings.TrimSpace(portion)
	return strings.EqualFold(p, "full") || strings.EqualFold(p, "og file")
}

type linkReader func(raw string) (core.AudioLink, bool)

func audioLink(raw string) (core.AudioLink, bool) {
	if file, ok := music.ParseFileLink(raw); ok {
		return core.AudioLink{Provider: core.AudioProvider(file.Provider), ExternalID: core.ProviderExternalID(file.ID), URL: file.PageURL}, true
	}
	return core.SoundCloudLink(raw)
}
