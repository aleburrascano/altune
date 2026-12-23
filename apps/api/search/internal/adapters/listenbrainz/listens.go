package listenbrainz

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"context"
	"errors"
	"net/http"
)

var ErrClientRequired = errors.New("listenbrainz: an HTTP client is required")

type Listens struct {
	client *http.Client
}

func NewListens(client *http.Client) (*Listens, error) {
	return &Listens{client: client}, nil
}

func (l *Listens) Counts(ctx context.Context, kind find.Kind, ids []core.MusicBrainzID) ([]store.ListenCount, error) {
	return nil, nil
}
