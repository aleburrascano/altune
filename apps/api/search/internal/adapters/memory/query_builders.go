package memory

import (
	"altune/api/search/internal/core"
	"altune/api/shared/ids"
)

const fakeQueryLimit = 20

func NewQuery(t TB, raw string) *core.SearchQuery {
	t.Helper()
	q, err := core.NewSearchQuery(raw, map[core.ResultKind]bool{
		core.ResultKindTrack:  true,
		core.ResultKindAlbum:  true,
		core.ResultKindArtist: true,
	}, fakeQueryLimit)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func NewUser() ids.UserId {
	return ids.Source(ids.Real).NewUserId()
}
