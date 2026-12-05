import type { UnreleasedSearchHit } from '@shared/catalog';
import type {
  Favorite as WireFavorite,
  FavoritesResponse as WireFavorites,
  UnreleasedSearchHit as WireUnreleasedHit,
} from '@shared/apiClient';

import type { Favorite, FavoritesResponse } from '@features/search/core/favorites';
import type { UnreleasedSearchResponse } from '@features/search/core/unreleased';

export function toFavorite(wire: WireFavorite): Favorite {
  return {
    kind: wire.kind,
    key: wire.key,
    title: wire.title,
    subtitle: wire.subtitle,
    image_url: wire.image_url,
  };
}

export function toFavorites(wire: WireFavorites): FavoritesResponse {
  return { items: wire.items.map(toFavorite), total: wire.total };
}

function toUnreleasedHit(wire: WireUnreleasedHit): UnreleasedSearchHit {
  return {
    key: wire.key,
    title: wire.title,
    artist: wire.artist,
    genius_id: wire.genius_id,
    tracker_key: wire.tracker_key,
    release_date: wire.release_date,
    cover_url: wire.cover_url,
    genius_url: wire.genius_url,
    has_media: wire.has_media,
    off_streaming: wire.off_streaming,
    quality_rank: wire.quality_rank,
    versions: wire.versions,
    best_version_title: wire.best_version_title,
    identity_key: wire.identity_key,
    quality: wire.quality,
    audio_links: wire.audio_links,
    open_url: wire.open_url,
    open_host: wire.open_host,
    extras: wire.extras,
  };
}

interface WireUnreleasedSearch {
  items: readonly WireUnreleasedHit[];
}

export function toUnreleasedSearch(wire: WireUnreleasedSearch): UnreleasedSearchResponse {
  return { items: wire.items.map(toUnreleasedHit) };
}
