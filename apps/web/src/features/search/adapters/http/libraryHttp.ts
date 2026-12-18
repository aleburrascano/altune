import { acquisitionStatusOf } from '@features/search/adapters/http/readers';
import type { NewTrack } from '@features/search/core/newTrack';
import type { LibraryTrack, LibraryTrackPage, SavedTrack } from '@features/search/core/owned';
import type { LibraryFilter, LibraryPort } from '@features/search/ports/searchPorts';
import type { components } from '@generated/wire.generated';
import type { ApiClient } from '@shared/apiClient';
import {
  fieldsOf,
  flagOf,
  listOf,
  numberOf,
  numberOrNull,
  route,
  textOf,
  textOrNull,
} from '@shared/apiClient';

type Schemas = components['schemas'];

const LIBRARY_TRACK_LIMIT = 100;

function parseLibraryTrack(value: unknown, at: string): LibraryTrack {
  const fields = fieldsOf(value, at);
  return {
    id: textOf(fields.id, `${at}.id`),
    title: textOf(fields.title, `${at}.title`),
    artist: textOf(fields.artist, `${at}.artist`),
    album: textOrNull(fields.album, `${at}.album`),
    durationSeconds: numberOrNull(fields.duration_seconds, `${at}.duration_seconds`),
    status: acquisitionStatusOf(fields.acquisition_status),
  };
}

function parseLibraryTrackPage(value: unknown): LibraryTrackPage {
  const fields = fieldsOf(value, 'tracks');
  return {
    items: listOf(fields.items, 'tracks.items', parseLibraryTrack),
    total: numberOf(fields.total, 'tracks.total'),
    hasMore: flagOf(fields.has_more, 'tracks.has_more'),
  };
}

function parseSavedTrack(value: unknown): SavedTrack {
  const fields = fieldsOf(value, 'track');
  return {
    id: textOf(fields.id, 'track.id'),
    status: acquisitionStatusOf(fields.acquisition_status),
  };
}

export async function libraryTracks(
  client: ApiClient,
  filter: LibraryFilter,
  signal: AbortSignal | undefined,
): Promise<LibraryTrackPage> {
  return parseLibraryTrackPage(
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
  );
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
