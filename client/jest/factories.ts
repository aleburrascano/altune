import { faker } from '@faker-js/faker';
import { Factory } from 'fishery';
import {
  asPlaylistId,
  asTrackId,
  type DiscoveryResult,
  type DiscoverySearchResponse,
  type ListTracksResponse,
  type PlaylistDetailResponse,
  type PlaylistResponse,
  type TrackResponse,
} from '@shared/catalog';
import type { usePlayback } from '@features/playback';

type PlaybackContextValue = ReturnType<typeof usePlayback>;

const REFERENCE_DATE = new Date('2026-01-01T00:00:00Z');

export function fixtureIdentityKey(title: string, artist: string): string {
  return `${title.toLowerCase()}|${artist.toLowerCase()}`;
}

export const trackResponseFactory = Factory.define<TrackResponse>(({ params }) => {
  const title = params.title ?? faker.music.songName();
  const artist = params.artist ?? faker.person.fullName();
  return {
    id: asTrackId(faker.string.uuid()),
    title,
    artist,
    identity_key: fixtureIdentityKey(title, artist),
    album: faker.lorem.words(2),
    duration_seconds: faker.number.int({ min: 60, max: 600 }),
    added_at: faker.date.past({ refDate: REFERENCE_DATE }).toISOString(),
    acquisition_status: 'ready',
    artwork_url: faker.image.url(),
    failure_reason: null,
    year: faker.number.int({ min: 1960, max: 2025 }),
    genre: faker.music.genre(),
    track_number: faker.number.int({ min: 1, max: 20 }),
    album_artist: faker.person.fullName(),
    isrc: faker.string.alphanumeric({ length: 12, casing: 'upper' }),
    audio_ref: null,
  };
});

export const listTracksResponseFactory = Factory.define<ListTracksResponse>(({ params }) => ({
  items: [],
  total: params.items?.length ?? 0,
  limit: 200,
  offset: 0,
  has_more: false,
}));

export const playlistResponseFactory = Factory.define<PlaylistResponse>(() => ({
  id: asPlaylistId(faker.string.uuid()),
  name: faker.music.album(),
  track_count: 0,
  preview_artwork_urls: [],
  created_at: faker.date.past({ refDate: REFERENCE_DATE }).toISOString(),
  updated_at: REFERENCE_DATE.toISOString(),
}));

export const playlistDetailResponseFactory = Factory.define<PlaylistDetailResponse>(
  ({ params }) => ({
    ...playlistResponseFactory.build({ track_count: params.tracks?.length ?? 0 }),
    total_duration_seconds: 0,
    tracks: [],
  }),
);

export const discoveryResultFactory = Factory.define<DiscoveryResult>(({ params }) => {
  const title = params.title ?? faker.music.songName();
  const subtitle = params.subtitle === undefined ? faker.person.fullName() : params.subtitle;
  return {
    kind: 'track',
    title,
    subtitle,
    ...((params.kind ?? 'track') === 'track'
      ? { identity_key: fixtureIdentityKey(title, subtitle ?? '') }
      : {}),
    image_url: null,
    confidence: 'high',
    sources: [
      {
        provider: 'deezer',
        external_id: faker.string.numeric(8),
        url: faker.internet.url(),
      },
    ],
    extras: {},
  };
});

export const discoverySearchResponseFactory = Factory.define<DiscoverySearchResponse>(
  ({ params }) => ({
    query: 'query',
    query_norm: 'query',
    results: [],
    sections: [],
    providers: [],
    partial: false,
    cache: { hit: false, fetched_at: null },
    total: params.results?.length ?? 0,
    offset: 0,
    has_more: false,
  }),
);

export function makeIdlePlayback(
  overrides: Partial<PlaybackContextValue> = {},
): PlaybackContextValue {
  return {
    status: 'idle',
    track: null,
    positionMs: 0,
    durationMs: 0,
    errorMessage: null,
    errorKind: null,
    play: jest.fn().mockResolvedValue(undefined),
    startQueue: jest.fn().mockResolvedValue(undefined),
    skipToQueueIndex: jest.fn().mockResolvedValue(undefined),
    reorderUpcoming: jest.fn().mockResolvedValue(undefined),
    appendToQueue: jest.fn().mockResolvedValue(undefined),
    insertNext: jest.fn().mockResolvedValue(undefined),
    skipNext: jest.fn().mockResolvedValue(undefined),
    skipPrevious: jest.fn().mockResolvedValue(undefined),
    removeQueueIndex: jest.fn().mockResolvedValue(undefined),
    pause: jest.fn(),
    resume: jest.fn(),
    seekTo: jest.fn(),
    setRate: jest.fn(),
    stop: jest.fn(),
    retry: jest.fn(),
    ...overrides,
  };
}
