import type {
  Hit,
  HitList,
  LibraryTrackPage,
  PlaybackPort,
  SearchPage,
  SearchPorts,
  UnreleasedHit,
} from '@features/search';

export function hitOf(overrides: Partial<Hit> = {}): Hit {
  return {
    kind: 'track',
    title: 'First Light',
    subtitle: 'Ada Artist',
    imageUrl: null,
    identityKey: 'track-key-1',
    favoriteKey: 'fav-1',
    sources: [{ provider: 'deezer', externalId: '100' }],
    year: null,
    durationSeconds: null,
    explicit: null,
    album: null,
    isrc: null,
    genre: null,
    mbid: null,
    trackNumber: null,
    previewUrl: null,
    featuredArtists: [],
    trackCount: null,
    recordType: 'unknown',
    ownedTrackId: null,
    ownedStatus: null,
    ownedCount: null,
    resultSignature: null,
    confidence: null,
    ...overrides,
  };
}

export function unreleasedHitOf(overrides: Partial<UnreleasedHit> = {}): UnreleasedHit {
  return {
    identityKey: 'u-1',
    title: 'Lost Demo',
    artistName: null,
    coverUrl: null,
    releaseDate: null,
    quality: null,
    versions: [],
    openUrl: null,
    openHost: null,
    offStreaming: false,
    geniusUrl: null,
    hasMedia: null,
    bestVersionTitle: null,
    audioLinks: [],
    ownedTrackId: null,
    ownedStatus: null,
    ...overrides,
  };
}

export function pageOf(overrides: Partial<SearchPage> = {}): SearchPage {
  return {
    providers: [],
    query: 'first light',
    offset: 0,
    hasMore: false,
    total: 0,
    partial: false,
    searchId: null,
    correctedQuery: null,
    originalQuery: null,
    topResult: null,
    sections: [],
    results: [],
    ...overrides,
  };
}

export function hitListOf(items: readonly Hit[]): HitList {
  return { items, outcome: 'ok' };
}

export function libraryPageOf(overrides: Partial<LibraryTrackPage> = {}): LibraryTrackPage {
  return { items: [], total: 0, hasMore: false, ...overrides };
}

export interface PlayedRequests {
  readonly port: PlaybackPort;
  readonly requests: Parameters<PlaybackPort['play']>[0][];
}

export function recordingPlayback(notice: string | null): PlayedRequests {
  const requests: PlayedRequests['requests'] = [];
  return {
    requests,
    port: {
      play: (request) => {
        requests.push(request);
        return { started: false, notice };
      },
    },
  };
}

function unscripted(name: string): () => Promise<never> {
  return () => Promise.reject(new Error(`${name} was not scripted`));
}

export function fakeSearchPorts(overrides: Partial<SearchPorts> = {}): SearchPorts {
  return {
    search: {
      search: () => Promise.resolve(pageOf()),
      suggest: () => Promise.resolve([]),
      listHistory: () => Promise.resolve([]),
      recordHistory: () => Promise.resolve(),
      clearHistory: () => Promise.resolve(),
      searchUnreleased: () => Promise.resolve([]),
    },
    detail: {
      albumTracks: () => Promise.resolve(hitListOf([])),
      relatedTracks: () => Promise.resolve(hitListOf([])),
      artistContent: () => Promise.resolve({ topTracks: hitListOf([]), albums: hitListOf([]) }),
      artistUnreleased: () => Promise.resolve({ items: [], pending: false }),
      libraryTracks: () => Promise.resolve(libraryPageOf()),
      musicBrainz: () => Promise.resolve({ year: null }),
      deezer: () => Promise.resolve({ featuredArtists: [] }),
      reportWrongAlbum: () => Promise.resolve(),
    },
    favorites: {
      list: () => Promise.resolve([]),
      add: () => Promise.resolve(),
      remove: () => Promise.resolve(),
    },
    library: {
      addTrack: unscripted('library.addTrack'),
      retryDownload: unscripted('library.retryDownload'),
    },
    playback: recordingPlayback(null).port,
    ...overrides,
  };
}
