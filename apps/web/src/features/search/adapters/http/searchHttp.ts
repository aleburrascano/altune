import {
  parseArtistContent,
  parseDeezer,
  parseLibraryTrackPage,
  parseMusicBrainz,
  parseSavedTrack,
  parseUnreleasedList,
  parseUnreleasedSearch,
} from '@features/search/adapters/http/entityDecode';
import {
  parseFavorites,
  parseHistory,
  parseHitList,
  parseSearchPage,
  parseSuggestions,
} from '@features/search/adapters/http/hitDecode';
import type { FavoriteRef, HitSource, WrongAlbumReport } from '@features/search/core/hit';
import type { NewTrack } from '@features/search/core/newTrack';
import type {
  DetailPort,
  FavoritesPort,
  LibraryPort,
  SearchPort,
} from '@features/search/ports/searchPorts';
import { buildWrongAlbum } from '@generated/events.generated';
import type { components } from '@generated/wire.generated';
import type { ApiClient } from '@shared/apiClient';
import { route } from '@shared/apiClient';
import { wrongAlbumPayload } from '@shared/telemetry';

type Schemas = components['schemas'];

const SUGGESTION_LIMIT = 8;
const HISTORY_LIMIT = 20;
const LIBRARY_TRACK_LIMIT = 100;
const ARTIST_ALBUMS_LIMIT = 50;
const ARTIST_TRACKS_LIMIT = 10;

export function createHttpSearchPort(client: ApiClient): SearchPort {
  return {
    search: async (request, signal) =>
      parseSearchPage(
        await client.get(
          route('/v1/discovery/search'),
          {
            q: request.q,
            kinds: request.kinds.length === 0 ? undefined : request.kinds.join(','),
            limit: request.limit,
            offset: request.offset > 0 ? request.offset : undefined,
            save_history: 'false',
            search_id: request.searchId ?? undefined,
          },
          signal,
        ),
      ),
    suggest: async (q, signal) =>
      parseSuggestions(
        await client.get(route('/v1/discovery/suggest'), { q, limit: SUGGESTION_LIMIT }, signal),
      ),
    listHistory: async (signal) =>
      parseHistory(
        await client.get(route('/v1/discovery/search-history'), { limit: HISTORY_LIMIT }, signal),
      ),
    recordHistory: async (query) => {
      const body: Schemas['RecordSearchHistoryRequest'] = { query };
      await client.send('POST', route('/v1/discovery/search-history'), body);
    },
    clearHistory: async () => {
      await client.send('DELETE', route('/v1/discovery/search-history'));
    },
    searchUnreleased: async (q, signal) =>
      parseUnreleasedSearch(
        await client.get(route('/v1/discovery/unreleased/search'), { q }, signal),
      ),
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
    musicBrainz: async (lookup, signal) =>
      parseMusicBrainz(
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
      ),
    deezer: async (lookup, signal) =>
      parseDeezer(
        await client.get(
          route('/v1/discovery/enrichment/deezer'),
          { kind: lookup.kind, title: lookup.title, subtitle: lookup.subtitle ?? undefined },
          signal,
        ),
      ),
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
    artistUnreleased: async (source, artistName, q, signal) =>
      parseUnreleasedList(
        await client.get(
          route('/v1/discovery/artists/{provider}/{externalId}/unreleased', source),
          { name: artistName, q: q === '' ? undefined : q },
          signal,
        ),
      ),
    libraryTracks: async (filter, signal) =>
      parseLibraryTrackPage(
        await client.get(
          route('/v1/tracks'),
          {
            limit: LIBRARY_TRACK_LIMIT,
            ...(filter.by === 'album'
              ? { album_key: filter.identityKey }
              : { artist_key: filter.identityKey }),
          },
          signal,
        ),
      ),
  };
}

const SENDABLE_PROVIDERS: readonly Schemas['Provider'][] = [
  'deezer',
  'musicbrainz',
  'soundcloud',
  'itunes',
  'theaudiodb',
  'discogs',
  'youtube',
  'applemusic',
  'spotify',
  'wikidata',
  'coverartarchive',
  'fanart',
  'genius',
  'ytmusic',
];

function favoriteSourceBody(source: HitSource | null): Schemas['FavoriteRequest'] {
  const provider = SENDABLE_PROVIDERS.find((known) => known === source?.provider);
  if (source === null || provider === undefined || source.externalId === '') return {};
  return { provider, external_id: source.externalId };
}

function favoriteBody(ref: FavoriteRef): Schemas['FavoriteRequest'] {
  const body: Schemas['FavoriteRequest'] = {
    kind: ref.kind,
    title: ref.title,
    subtitle: ref.subtitle ?? '',
    ...favoriteSourceBody(ref.source),
  };
  return ref.imageUrl === null ? body : { ...body, image_url: ref.imageUrl };
}

export function createHttpFavoritesPort(client: ApiClient): FavoritesPort {
  return {
    list: async (signal) =>
      parseFavorites(await client.get(route('/v1/discovery/favorites'), {}, signal)),
    add: async (ref) => {
      await client.send('PUT', route('/v1/discovery/favorites'), favoriteBody(ref));
    },
    remove: async (ref) => {
      await client.send('DELETE', route('/v1/discovery/favorites'), favoriteBody(ref));
    },
  };
}

function createTrackBody(track: NewTrack): Schemas['CreateTrackRequest'] {
  return {
    title: track.title,
    artist: track.artist,
    album: track.album,
    artwork_url: track.artworkUrl,
    duration_seconds: track.durationSeconds,
    isrc: track.isrc,
    genre: track.genre,
    year: track.year,
    track_number: track.trackNumber,
    mbid: track.mbid,
    explicit: track.explicit,
    featured_artists: track.featuredArtists.map((name) => ({ name })),
    sources: track.sources.map((source) => ({
      provider: source.provider,
      external_id: source.externalId,
    })),
  };
}

export function createHttpLibraryPort(client: ApiClient): LibraryPort {
  return {
    addTrack: async (track) =>
      parseSavedTrack(await client.send('POST', route('/v1/tracks'), createTrackBody(track))),
    retryDownload: async (trackId) => {
      await client.send('POST', route('/v1/tracks/{trackId}/retry', { trackId }));
    },
  };
}
