package cache

import (
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/search/internal/ports"
	"altune/go-api/internal/shared/logging"
	"context"
	"log/slog"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

var _ ports.IdentityStore = (*RedisIdentityStore)(nil)

const identityTTL = 30 * 24 * time.Hour

type RedisIdentityStore struct {
	inner ports.IdentityStore
	redisJSON
}

func NewRedisIdentityStore(inner ports.IdentityStore, client *goredis.Client, signal *Signal) (*RedisIdentityStore, error) {
	base, err := newRedisJSON(client, signal)
	if err != nil {
		return nil, err
	}
	return &RedisIdentityStore{inner: inner, redisJSON: base}, nil
}

type identityEntry struct {
	MBID string                        `json:"mbid"`
	Xref map[domain.ProviderKey]string `json:"xref"`
}

func (s *RedisIdentityStore) LookupByProviderID(
	ctx context.Context,
	kind domain.ResultKind,
	provider domain.ProviderKey, externalID string,
) (string, map[domain.ProviderKey]string, bool) {
	if provider == "" || externalID == "" {
		return "", nil, false
	}
	key := identityKey(kind, provider, externalID)
	if e, ok := s.cached(ctx, key); ok {
		return e.MBID, e.Xref, true
	}
	mbid, xref, ok := s.inner.LookupByProviderID(ctx, kind, provider, externalID)
	if !ok {
		return "", nil, false
	}
	s.backfill(ctx, key, identityEntry{MBID: mbid, Xref: xref})
	return mbid, xref, true
}

func (s *RedisIdentityStore) cached(ctx context.Context, key string) (identityEntry, bool) {
	if s.disabled() {
		return identityEntry{}, false
	}
	e, ok := getJSON[identityEntry](ctx, s.redisJSON, key)
	return e, ok && e.MBID != ""
}

func (s *RedisIdentityStore) LookupByProviderIDs(ctx context.Context, refs []ports.IdentityRef) map[ports.IdentityRef]ports.IdentityHit {
	return s.inner.LookupByProviderIDs(ctx, refs)
}

func (s *RedisIdentityStore) backfill(ctx context.Context, key string, entry identityEntry) {
	if s.disabled() {
		return
	}
	if err := s.setJSON(ctx, key, entry, identityTTL); err != nil {
		slog.DebugContext(ctx, "identity.cache_backfill_failed", logging.KeyError, err)
	}
}

func identityKey(kind domain.ResultKind, provider domain.ProviderKey, externalID string) string {
	return hashKey("discovery:identity:v1:"+kind.String()+":", provider.String()+"|"+externalID)
}
