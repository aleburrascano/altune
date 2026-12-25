package musicbrainz

import (
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/ports"
	"context"
	"errors"
	"net/http"
)

var (
	_ ports.CatalogFeed = (*Replication)(nil)

	ErrReplicationClientRequired = errors.New("musicbrainz replication: an HTTP client is required")
	ErrReplicationBaseRequired   = errors.New("musicbrainz replication: the base address of the packets is required")
	ErrReplicationTokenRequired  = errors.New("musicbrainz replication: a replication token is required")
)

const ReplicationBase = "https://metabrainz.org/api/musicbrainz/"

type Replication struct {
	client *http.Client
	base   string
	token  string
}

func NewReplication(client *http.Client, base, token string) (*Replication, error) {
	return &Replication{client: client, base: base, token: token}, nil
}

func (r *Replication) Packet(ctx context.Context, n catalog.Sequence) (catalog.Packet, error) {
	return catalog.Packet{}, nil
}
