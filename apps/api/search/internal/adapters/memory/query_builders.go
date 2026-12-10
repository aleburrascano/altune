package memory

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/ids"
)

const fakeQueryLimit = 20

func NewQuery(t TB, raw string) *domain.SearchQuery {
	t.Helper()
	q, err := domain.NewSearchQuery(raw, map[domain.ResultKind]bool{
		domain.ResultKindTrack:  true,
		domain.ResultKindAlbum:  true,
		domain.ResultKindArtist: true,
	}, fakeQueryLimit)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func NewUser() ids.UserId {
	return ids.Source(ids.Real).NewUserId()
}
