import { getCredits, getReleaseFacts } from '@features/search/adapters/http/enrichmentHttp';
import { libraryTracks } from '@features/search/adapters/http/libraryHttp';
import { parseHit } from '@features/search/adapters/http/resultReader';
import { artistUnreleased } from '@features/search/adapters/http/unreleasedHttp';
import type { ArtistContent, HitList, ProviderOutcome } from '@features/search/core/listView';
import type { ContentFailure } from '@features/search/core/providers';
import { UNKNOWN_PROVIDER } from '@features/search/core/providers';
import type { DetailPort, WrongAlbumReport } from '@features/search/ports/searchPorts';
import { buildWrongAlbum } from '@generated/events.generated';
import type { components } from '@generated/wire.generated';
import type { ApiClient } from '@shared/apiClient';
import { fieldsOf, flagOrNull, listOrNone, route, textOrNull } from '@shared/apiClient';
import { wrongAlbumPayload } from '@shared/telemetry';

type Schemas = components['schemas'];

const ARTIST_ALBUMS_LIMIT = 50;
const ARTIST_TRACKS_LIMIT = 10;

const FAILURE_NAMES: Readonly<Record<string, ContentFailure>> = {
  content_unserved: 'unserved',
  provider_timeout: 'timeout',
  provider_rate_limited: 'rate_limited',
  provider_circuit_open: 'circuit_open',
  provider_error: 'error',
};

function outcomeOf(status: unknown): ProviderOutcome {
  if (status === 'ok') return 'ok';
  return status === 'pending' ? 'pending' : 'failed';
}

function failureOf(value: unknown, at: string): ContentFailure | null {
  const code = textOrNull(value, at);
  if (code === null || code === '') return null;
  return FAILURE_NAMES[code.slice(code.lastIndexOf('.') + 1)] ?? 'unknown';
}

function parseHitList(value: unknown, at: string): HitList {
  const fields = fieldsOf(value, at);
  const provider = textOrNull(fields.provider_name, `${at}.provider_name`);
  return {
    items: listOrNone(fields.items, `${at}.items`, parseHit),
    outcome: outcomeOf(fields.status),
    failure: failureOf(fields.code, `${at}.code`),
    partial: flagOrNull(fields.partial, `${at}.partial`) ?? false,
    provider: provider === UNKNOWN_PROVIDER ? null : provider,
  };
}

function parseArtistContent(value: unknown): ArtistContent {
  const fields = fieldsOf(value, 'artist-content');
  return {
    topTracks: parseHitList(fields.top_tracks, 'artist-content.top_tracks'),
    albums: parseHitList(fields.albums, 'artist-content.albums'),
  };
}

export interface EventClock {
  readonly now: () => number;
}

function wrongAlbumBody(
  report: WrongAlbumReport,
  clock: EventClock,
): Schemas['DiscoveryEventRequest'] {
  return {
    ...buildWrongAlbum(wrongAlbumPayload(report), report.searchId ?? undefined),
    event_id: report.eventId,
    client_occurred_at: new Date(clock.now()).toISOString(),
  };
}

export function createHttpDetailPort(client: ApiClient, clock: EventClock): DetailPort {
  return {
    releaseFacts: (lookup, signal) => getReleaseFacts(client, lookup, signal),
    credits: (lookup, signal) => getCredits(client, lookup, signal),
    reportWrongAlbum: async (report) => {
      await client.send('POST', route('/v1/discovery/events'), wrongAlbumBody(report, clock));
    },
    albumTracks: async (source, hint, signal) =>
      parseHitList(
        await client.get(
          route('/v1/discovery/albums/{provider}/{externalId}/tracks', source),
          { title: hint.title, artist: hint.artist ?? undefined },
          signal,
        ),
        'album-tracks',
      ),
    relatedTracks: async (source, signal) =>
      parseHitList(
        await client.get(
          route('/v1/discovery/tracks/{provider}/{externalId}/related', source),
          {},
          signal,
        ),
        'related',
      ),
    artistContent: async (source, signal) =>
      parseArtistContent(
        await client.get(
          route('/v1/discovery/artists/{provider}/{externalId}/content', source),
          { albums_limit: ARTIST_ALBUMS_LIMIT, tracks_limit: ARTIST_TRACKS_LIMIT },
          signal,
        ),
      ),
    artistPage: () =>
      Promise.resolve({
        about: {
          name: '',
          imageUrl: null,
          description: null,
          audience: null,
          views: null,
          area: null,
          genres: [],
          rating: null,
        },
        sections: [],
      }),
    artistUnreleased: (source, artistName, q, signal) =>
      artistUnreleased(client, { source, artistName, q }, signal),
    libraryTracks: (filter, signal) => libraryTracks(client, filter, signal),
  };
}
