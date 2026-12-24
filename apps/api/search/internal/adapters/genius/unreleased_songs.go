package genius

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"context"
	"errors"
	"net/http"
)

var _ ports.GeniusSongs = (*UnreleasedSongs)(nil)

var (
	ErrUnreleasedClientRequired = errors.New("genius unreleased songs: an HTTP client is required")
	ErrUnreleasedTokenRequired  = errors.New("genius unreleased songs: an access token is required")
)

type UnreleasedSongs struct {
	client *http.Client
	token  string
}

func NewUnreleasedSongs(client *http.Client, accessToken string) (*UnreleasedSongs, error) {
	return &UnreleasedSongs{client: client, token: accessToken}, nil
}

func (g *UnreleasedSongs) FindArtist(ctx context.Context, name string, page store.GeniusPage) (unreleased.GeniusArtistID, bool, error) {
	return 0, false, nil
}

func (g *UnreleasedSongs) ArtistSongs(ctx context.Context, artist unreleased.GeniusArtistID) ([]unreleased.GeniusSong, error) {
	return nil, nil
}

func (g *UnreleasedSongs) SongDetail(ctx context.Context, song core.GeniusID) (unreleased.Detail, error) {
	return unreleased.Detail{}, nil
}

func (g *UnreleasedSongs) Budget() unreleased.Budget { return unreleased.Budget{} }
