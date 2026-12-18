import { parseFeaturedArtist } from '@features/search/adapters/http/readers';
import type { Credits, ReleaseFacts } from '@features/search/core/enrichment';
import type { FeaturedArtist } from '@features/search/core/hit';
import type { EnrichmentLookup } from '@features/search/ports/searchPorts';
import type { ApiClient, Fields } from '@shared/apiClient';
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

type ReleaseContent = Omit<ReleaseFacts, 'ratingVotes' | 'degraded'>;

const NO_RELEASE_CONTENT: ReleaseContent = {
  year: null,
  genres: NO_NAMES,
  rating: null,
  primaryType: null,
  secondaryTypes: NO_NAMES,
  artworkUrl: null,
};

function positiveOrNull(value: number | null): number | null {
  return value !== null && value > 0 ? value : null;
}

function releaseContentOf(
  fields: Fields,
  year: number | null,
  rating: number | null,
): ReleaseContent {
  return {
    year,
    genres: listOrNone(fields.genres, 'enrichment.genres', textOf),
    rating,
    primaryType: textOrNull(fields.primary_type, 'enrichment.primary_type'),
    secondaryTypes: listOrNone(fields.secondary_types, 'enrichment.secondary_types', textOf),
    artworkUrl: webUrlOrNull(textOrNull(fields.artwork_url, 'enrichment.artwork_url')),
  };
}

function parseReleaseFacts(value: unknown): ReleaseFacts {
  const fields = fieldsOf(value, 'enrichment');
  const year = positiveOrNull(numberOrNull(fields.year, 'enrichment.year'));
  const has = flagOf(fields.has_content, 'enrichment.has_content');
  const rating = positiveOrNull(numberOrNull(fields.rating, 'enrichment.rating'));
  return {
    ...(has ? releaseContentOf(fields, year, rating) : NO_RELEASE_CONTENT),
    ratingVotes: numberOrNull(fields.rating_votes, 'enrichment.rating_votes') ?? 0,
    degraded: flagOrNull(fields.degraded, 'enrichment.degraded') ?? false,
  };
}

function parseCredits(value: unknown): Credits {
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

export async function getReleaseFacts(
  client: ApiClient,
  lookup: EnrichmentLookup,
  signal: AbortSignal | undefined,
): Promise<ReleaseFacts> {
  return parseReleaseFacts(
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

export async function getCredits(
  client: ApiClient,
  lookup: EnrichmentLookup,
  signal: AbortSignal | undefined,
): Promise<Credits> {
  return parseCredits(
    await client.get(
      route('/v1/discovery/enrichment/deezer'),
      { kind: lookup.kind, title: lookup.title, subtitle: lookup.subtitle ?? undefined },
      signal,
    ),
  );
}
