package ytdlp

import "altune/api/download/internal/core"

func searchQueries(req core.FindRequest) []string {
	var queries []string
	if req.ISRC != "" {
		queries = append(queries, string(req.ISRC))
	}
	queries = append(queries, req.Title+" "+req.Artist)
	if req.Album != "" {
		queries = append(queries, req.Title+" "+req.Artist+" "+req.Album)
	}
	queries = append(queries, req.Title+" "+req.Artist+" audio")
	return queries
}
