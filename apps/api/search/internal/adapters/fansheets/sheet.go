package fansheets

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/music"
	"strings"
)

type trackerRow struct {
	title        string
	quality      string
	links        []domain.AudioLink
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

type linkReader func(raw string) (domain.AudioLink, bool)

func audioLink(raw string) (domain.AudioLink, bool) {
	if file, ok := music.ParseFileLink(raw); ok {
		return domain.AudioLink{Provider: domain.AudioProvider(file.Provider), ExternalID: domain.ProviderExternalID(file.ID), URL: file.PageURL}, true
	}
	return domain.SoundCloudLink(raw)
}
