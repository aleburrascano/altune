import type { ApiClient } from '@shared/apiClient';
import type { components } from '@generated/wire.generated';
import {
  parseFavorites,
  parseHistory,
  parseHitList,
  parseSearchPage,
  parseSuggestions,
} from '@features/search/adapters/http/hitDecode';
import {
  parseDeezer,
  parseMusicBrainz,
  parseArtistContent,
  parseLibraryTrackPage,
  parseSavedTrack,
  parseUnreleasedList,
  parseUnreleasedSearch,
} from '@features/search/adapters/http/entityDecode';
import type { FavoriteRef, WrongAlbumReport } from '@features/search/core/hit';
import type { NewTrack } from '@features/search/core/newTrack';
import type {
  DetailPort,
  FavoritesPort,
  LibraryPort,
  SearchPort,
} from '@features/search/ports/searchPorts';

type Schemas = components['schemas'];

const SUGGESTION_LIMIT = 8;
const HISTORY_LIMIT = 20;
const LIBRARY_TRACK_LIMIT = 100;
const ARTIST_ALBUMS_LIMIT = 50;
const ARTIST_TRACKS_LIMIT = 10;
const DISCOVERY = '/v1/discovery';

function entityPath(kind: 'albums' | 'artists' | 'tracks', provider: string, id: string): string {
  return `${DISCOVERY}/${kind}/${encodeURIComponent(provider)}/${encodeURIComponent(id)}`;
}

export function createHttpSearchPort(client: ApiClient): SearchPort {
  return {
    search: async (request, signal) =>
      parseSearchPage(
        await client.get(
          `${DISCOVERY}/search`,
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
        await client.get(`${DISCOVERY}/suggest`, { q, limit: SUGGESTION_LIMIT }, signal),
      ),
    listHistory: async (signal) =>
      parseHistory(
        await client.get(`${DISCOVERY}/search-history`, { limit: HISTORY_LIMIT }, signal),
      ),
    recordHistory: async (query) => {
      const body: Schemas['RecordSearchHistoryRequest'] = { query };
      await client.send('POST', `${DISCOVERY}/search-history`, body);
    },
    clearHistory: async () => {
      await client.send('DELETE', `${DISCOVERY}/search-history`);
    },
    searchUnreleased: async (q, signal) =>
      parseUnreleasedSearch(await client.get(`${DISCOVERY}/unreleased/search`, { q }, signal)),
  };
}

export interface EventClock {
  readonly now: () => number;
  readonly newId: () => string;
}

function wrongAlbumBody(
  report: WrongAlbumReport,
  clock: EventClock,
): Schemas['DiscoveryEventRequest'] {
  return {
    type: 'wrong_album',
    event_id: clock.newId(),
    client_occurred_at: new Date(clock.now()).toISOString(),
    payload: {
      kind: report.kind,
      title: report.title,
      subtitle: report.subtitle,
      album: report.album,
      ...(report.resultSignature === null ? null : { result_signature: report.resultSignature }),
    },
  };
}

export function createHttpDetailPort(client: ApiClient, clock: EventClock): DetailPort {
  return {
    musicBrainz: async (lookup, signal) =>
      parseMusicBrainz(
        await client.get(
          `${DISCOVERY}/enrichment`,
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
          `${DISCOVERY}/enrichment/deezer`,
          { kind: lookup.kind, title: lookup.title, subtitle: lookup.subtitle ?? undefined },
          signal,
        ),
      ),
    reportWrongAlbum: async (report) => {
      await client.send('POST', `${DISCOVERY}/events`, wrongAlbumBody(report, clock));
    },
    albumTracks: async (source, hint, signal) =>
      parseHitList(
        await client.get(
          `${entityPath('albums', source.provider, source.externalId)}/tracks`,
          { title: hint.title, artist: hint.artist ?? undefined },
          signal,
        ),
        'album-tracks',
      ),
    relatedTracks: async (source, signal) =>
      parseHitList(
        await client.get(
          `${entityPath('tracks', source.provider, source.externalId)}/related`,
          {},
          signal,
        ),
        'related',
      ),
    artistContent: async (source, signal) =>
      parseArtistContent(
        await client.get(
          `${entityPath('artists', source.provider, source.externalId)}/content`,
          { albums_limit: ARTIST_ALBUMS_LIMIT, tracks_limit: ARTIST_TRACKS_LIMIT },
          signal,
        ),
      ),
    artistUnreleased: async (source, artistName, q, signal) =>
      parseUnreleasedList(
        await client.get(
          `${entityPath('artists', source.provider, source.externalId)}/unreleased`,
          { name: artistName, q: q === '' ? undefined : q },
          signal,
        ),
      ),
    libraryTracks: async (filter, signal) =>
      parseLibraryTrackPage(
        await client.get(
          '/v1/tracks',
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

function favoriteBody(ref: FavoriteRef): Schemas['FavoriteRequest'] {
  const body: Schemas['FavoriteRequest'] = {
    kind: ref.kind,
    title: ref.title,
    subtitle: ref.subtitle ?? '',
  };
  return ref.imageUrl === null ? body : { ...body, image_url: ref.imageUrl };
}

export function createHttpFavoritesPort(client: ApiClient): FavoritesPort {
  return {
    list: async (signal) => parseFavorites(await client.get(`${DISCOVERY}/favorites`, {}, signal)),
    add: async (ref) => {
      await client.send('PUT', `${DISCOVERY}/favorites`, favoriteBody(ref));
    },
    remove: async (ref) => {
      await client.send('DELETE', `${DISCOVERY}/favorites`, favoriteBody(ref));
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
      parseSavedTrack(await client.send('POST', '/v1/tracks', createTrackBody(track))),
    retryDownload: async (trackId) => {
      await client.send('POST', `/v1/tracks/${encodeURIComponent(trackId)}/retry`);
    },
  };
}
