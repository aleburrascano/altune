import { parseFeaturedArtist } from '@features/search/adapters/http/readers';
import type { DeezerEnrichment, MusicBrainzEnrichment } from '@features/search/core/enrichment';
import type { FeaturedArtist } from '@features/search/core/hit';
import type { EnrichmentLookup } from '@features/search/ports/searchPorts';
import type { ApiClient } from '@shared/apiClient';
import {
  fieldsOf,
  flagOf,
  flagOrNull,
  listOrNone,
  numberOrNull,
  route,
  textOf,
  textOrNull,
} from '@shared/apiClient';
import { webUrlOrNull } from '@shared/ui';

const NO_NAMES: readonly string[] = [];
const NO_ARTISTS: readonly FeaturedArtist[] = [];

function parseMusicBrainz(value: unknown): MusicBrainzEnrichment {
  const fields = fieldsOf(value, 'enrichment');
  const year = numberOrNull(fields.year, 'enrichment.year');
  const has = flagOf(fields.has_content, 'enrichment.has_content');
  const rating = numberOrNull(fields.rating, 'enrichment.rating');
  return {
    year: has && year !== null && year > 0 ? year : null,
    genres: has ? listOrNone(fields.genres, 'enrichment.genres', textOf) : NO_NAMES,
    rating: has && rating !== null && rating > 0 ? rating : null,
    ratingVotes: numberOrNull(fields.rating_votes, 'enrichment.rating_votes') ?? 0,
    primaryType: has ? textOrNull(fields.primary_type, 'enrichment.primary_type') : null,
    secondaryTypes: has
      ? listOrNone(fields.secondary_types, 'enrichment.secondary_types', textOf)
      : NO_NAMES,
    artworkUrl: has ? webUrlOrNull(textOrNull(fields.artwork_url, 'enrichment.artwork_url')) : null,
    degraded: flagOrNull(fields.degraded, 'enrichment.degraded') ?? false,
  };
}

function parseDeezer(value: unknown): DeezerEnrichment {
  const fields = fieldsOf(value, 'deezer-enrichment');
  const has = flagOf(fields.has_content, 'deezer-enrichment.has_content');
  return {
    featuredArtists: has
      ? listOrNone(
          fields.featured_artists,
          'deezer-enrichment.featured_artists',
          parseFeaturedArtist,
        )
      : NO_ARTISTS,
    genres: has ? listOrNone(fields.genres, 'deezer-enrichment.genres', textOf) : NO_NAMES,
    label: has ? textOrNull(fields.label, 'deezer-enrichment.label') : null,
    explicit: has && flagOrNull(fields.explicit, 'deezer-enrichment.explicit') === true,
    degraded: flagOrNull(fields.degraded, 'deezer-enrichment.degraded') ?? false,
  };
}

export async function musicBrainzEnrichment(
  client: ApiClient,
  lookup: EnrichmentLookup,
  signal: AbortSignal | undefined,
): Promise<MusicBrainzEnrichment> {
  return parseMusicBrainz(
    await client.get(
      route('/v1/discovery/enrichment'),
      {
        kind: lookup.kind,
        title: lookup.title,
        subtitle: lookup.subtitle ?? undefined,
        mbid: lookup.mbid ?? undefined,
      },
      signal,
    ),
  );
}

export async function deezerEnrichment(
  client: ApiClient,
  lookup: EnrichmentLookup,
  signal: AbortSignal | undefined,
): Promise<DeezerEnrichment> {
  return parseDeezer(
    await client.get(
      route('/v1/discovery/enrichment/deezer'),
      { kind: lookup.kind, title: lookup.title, subtitle: lookup.subtitle ?? undefined },
      signal,
    ),
  );
}
