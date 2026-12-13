import type {
  AlbumGroup,
  ArtistGroup,
  LibraryPorts,
  LibraryTrack,
  NowPlaying,
  NowPlayingStore,
  PlaybackPort,
  Playlist,
  PlaylistDetail,
  TrackPage,
} from '@features/library';

export const ADDED_AT = '2026-03-05T12:00:00Z';
export const UPDATED_AT = '2026-04-09T12:00:00Z';

export function trackOf(overrides: Partial<LibraryTrack> = {}): LibraryTrack {
  return {
    id: 'track-1',
    title: 'First Light',
    artist: 'Ada Artist',
    album: 'Dawn',
    artworkUrl: null,
    durationSeconds: 215,
    trackNumber: null,
    year: null,
    albumKey: 'album-identity-1',
    artistKey: 'artist-identity-1',
    status: 'ready',
    addedAt: ADDED_AT,
    albumArtist: null,
    genre: null,
    featuredArtists: [],
    failureMessage: null,
    failureReason: null,
    ...overrides,
  };
}

export function trackPageOf(items: readonly LibraryTrack[], overrides: Partial<TrackPage> = {}) {
  return { items, total: items.length, offset: 0, hasMore: false, ...overrides };
}

export function albumOf(overrides: Partial<AlbumGroup> = {}): AlbumGroup {
  return {
    key: 'album-key-1',
    identityKey: 'album-identity-1',
    album: 'Dawn',
    artist: 'Ada Artist',
    artworkUrl: null,
    year: 1999,
    trackCount: 3,
    ...overrides,
  };
}

export function artistOf(overrides: Partial<ArtistGroup> = {}): ArtistGroup {
  return {
    key: 'artist-key-1',
    identityKey: 'artist-identity-1',
    artist: 'Ada Artist',
    artworkUrl: null,
    trackCount: 5,
    ...overrides,
  };
}

export function playlistOf(overrides: Partial<Playlist> = {}): Playlist {
  return {
    id: 'playlist-1',
    name: 'Morning',
    trackCount: 2,
    artworkUrls: [],
    createdAt: ADDED_AT,
    updatedAt: UPDATED_AT,
    ...overrides,
  };
}

export function playlistDetailOf(overrides: Partial<PlaylistDetail> = {}): PlaylistDetail {
  return {
    ...playlistOf(),
    totalDurationSeconds: 600,
    tracks: [trackOf()],
    ...overrides,
  };
}

export interface PlayedTracks {
  readonly port: PlaybackPort;
  readonly requests: Parameters<PlaybackPort['play']>[0][];
  readonly shuffles: Parameters<PlaybackPort['shuffle']>[0][];
  readonly queued: Parameters<PlaybackPort['queue']>[0][];
  readonly warmed: (readonly string[])[];
}

export interface PlayingNow {
  readonly store: NowPlayingStore;
  readonly show: (trackId: string | null, paused?: boolean) => void;
  readonly subscriptions: () => number;
}

export function fakeNowPlaying(initial: NowPlaying = { trackId: null, paused: true }): PlayingNow {
  let shown = initial;
  let subscribed = 0;
  const listeners = new Set<() => void>();
  return {
    subscriptions: () => subscribed,
    store: {
      subscribe: (listener) => {
        subscribed += 1;
        listeners.add(listener);
        return () => {
          listeners.delete(listener);
        };
      },
      getSnapshot: () => shown,
    },
    show: (trackId, paused = false) => {
      shown = { trackId, paused };
      for (const listener of listeners) listener();
    },
  };
}

export function recordingLibraryPlayback(
  notice: string | null,
  nowPlaying: NowPlayingStore = fakeNowPlaying().store,
): PlayedTracks {
  const requests: PlayedTracks['requests'] = [];
  const shuffles: PlayedTracks['shuffles'] = [];
  const queued: PlayedTracks['queued'] = [];
  const warmed: (readonly string[])[] = [];
  return {
    requests,
    shuffles,
    queued,
    warmed,
    port: {
      nowPlaying,
      play: (request) => {
        requests.push(request);
        return { started: false, notice };
      },
      shuffle: (request) => {
        shuffles.push(request);
        return { started: true, notice };
      },
      queue: (request) => {
        queued.push(request);
        return { started: true, notice };
      },
      warm: (trackIds) => {
        warmed.push(trackIds);
      },
    },
  };
}

function unscripted(name: string): () => Promise<never> {
  return () => Promise.reject(new Error(`${name} was not scripted`));
}

export function fakeLibraryPorts(overrides: Partial<LibraryPorts> = {}): LibraryPorts {
  return {
    library: {
      tracks: () => Promise.resolve(trackPageOf([])),
      albums: () => Promise.resolve({ items: [], total: 0 }),
      artists: () => Promise.resolve({ items: [], total: 0 }),
      featuring: () => Promise.resolve({ items: [], total: 0 }),
      facts: () => Promise.resolve(null),
      deleteTrack: unscripted('library.deleteTrack'),
      retryDownload: unscripted('library.retryDownload'),
      reacquire: unscripted('library.reacquire'),
      setTrackNumber: unscripted('library.setTrackNumber'),
    },
    playlists: {
      list: () => Promise.resolve({ items: [], total: 0 }),
      detail: unscripted('playlists.detail'),
      create: unscripted('playlists.create'),
      rename: unscripted('playlists.rename'),
      remove: unscripted('playlists.remove'),
      addTracks: unscripted('playlists.addTracks'),
      removeTracks: unscripted('playlists.removeTracks'),
      reorder: unscripted('playlists.reorder'),
    },
    playback: recordingLibraryPlayback(null).port,
    newKey: () => 'key-1',
    ...overrides,
  };
}
