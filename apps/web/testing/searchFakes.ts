import type {
  PlaybackPort,
  SearchPorts,
  VisibilityEntry,
  VisibilityWatch,
  WatchVisibility,
} from '@features/search';
import {
  createHttpDetailPort,
  createHttpFavoritesPort,
  createHttpLibraryPort,
  createHttpSearchPort,
} from '@features/search';
import type { AlbumPage } from '@features/search/core/albumPage';
import type { ArtistPage } from '@features/search/core/artistPage';
import type { Credits, ReleaseFacts } from '@features/search/core/enrichment';
import type { Hit } from '@features/search/core/hit';
import { NO_DETAILS } from '@features/search/core/hit';
import type { HitList } from '@features/search/core/listView';
import type { LibraryTrackPage } from '@features/search/core/owned';
import type { SearchPage } from '@features/search/core/resultPage';
import type { UnreleasedHit, UnreleasedVersion } from '@features/search/core/unreleased';
import { createApiClient } from '@shared/apiClient';
import type { ScriptedFetch, ScriptedReply } from '@testing/scriptedFetch';
import { scriptedFetch } from '@testing/scriptedFetch';

export const API_BASE = 'https://api.example.com';

export interface HttpSearchPorts
  extends Pick<SearchPorts, 'search' | 'detail' | 'favorites' | 'library'> {
  readonly script: ScriptedFetch;
}

export function httpSearchPorts(
  replies: readonly ScriptedReply[],
  now: () => number = () => 0,
): HttpSearchPorts {
  const script = scriptedFetch(replies);
  const client = createApiClient(
    { baseUrl: API_BASE },
    {
      fetch: script.fetch,
      accessToken: () => Promise.resolve('tok'),
      newCorrelationId: () => 'corr-1',
    },
  );
  return {
    script,
    search: createHttpSearchPort(client),
    detail: createHttpDetailPort(client, { now }),
    favorites: createHttpFavoritesPort(client),
    library: createHttpLibraryPort(client),
  };
}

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
    links: [],
    details: NO_DETAILS,
    hasLyrics: false,
    inLibrary: false,
    collapsedArtists: 0,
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

export function releaseFactsOf(overrides: Partial<ReleaseFacts> = {}): ReleaseFacts {
  return {
    year: null,
    genres: [],
    rating: null,
    ratingVotes: 0,
    primaryType: null,
    secondaryTypes: [],
    artworkUrl: null,
    degraded: false,
    ...overrides,
  };
}

export function creditsOf(overrides: Partial<Credits> = {}): Credits {
  return {
    featuredArtists: [],
    genres: [],
    label: null,
    explicit: false,
    degraded: false,
    ...overrides,
  };
}

export function versionOf(overrides: Partial<UnreleasedVersion> = {}): UnreleasedVersion {
  return {
    title: 'Demo take',
    label: null,
    quality: null,
    openUrl: null,
    openHost: null,
    audioLinks: [],
    durationSeconds: null,
    releaseDate: null,
    ...overrides,
  };
}

export function pageOf(overrides: Partial<SearchPage> = {}): SearchPage {
  return {
    related: [],
    providers: [],
    query: 'first light',
    offset: 0,
    hasMore: false,
    total: overrides.results?.length ?? 0,
    partial: false,
    searchId: 'search-1',
    correctedQuery: null,
    originalQuery: null,
    topResult: null,
    sections: [],
    results: [],
    ...overrides,
  };
}

export function hitListOf(items: readonly Hit[], overrides: Partial<HitList> = {}): HitList {
  return { items, outcome: 'ok', failure: null, partial: false, provider: null, ...overrides };
}

export function artistPageOf(overrides: Partial<ArtistPage> = {}): ArtistPage {
  return {
    about: {
      imageUrl: null,
      description: null,
      audience: null,
      views: null,
      area: null,
      genres: [],
      rating: null,
    },
    sections: [],
    ...overrides,
  };
}

export function albumPageOf(overrides: Partial<AlbumPage> = {}): AlbumPage {
  return {
    about: {
      title: 'Dawn',
      artists: ['Ada Artist'],
      year: null,
      releaseType: null,
      explicit: false,
      imageUrl: null,
      label: null,
      genres: [],
      rating: null,
      copyright: null,
      sources: [{ provider: 'youtube', externalId: 'MPREb_dawnAlbum01' }],
      links: [{ provider: 'youtube', url: 'https://music.youtube.com/browse/MPREb_dawnAlbum01' }],
      identityKey: 'dawn|ada artist',
    },
    tracks: [],
    ...overrides,
  };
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
      artistPage: () => Promise.resolve(artistPageOf()),
      albumPage: () => Promise.resolve(albumPageOf()),
      artistUnreleased: () => Promise.resolve({ items: [], pending: false }),
      libraryTracks: () => Promise.resolve(libraryPageOf()),
      releaseFacts: () => Promise.resolve(releaseFactsOf()),
      credits: () => Promise.resolve(creditsOf()),
      reportWrongAlbum: () => Promise.resolve(),
    },
    favorites: {
      list: () => Promise.resolve({ items: [], total: 0 }),
      add: () => Promise.resolve(),
      remove: () => Promise.resolve(),
    },
    library: {
      addTrack: unscripted('library.addTrack'),
    },
    downloads: { retry: unscripted('downloads.retry') },
    playback: recordingPlayback(null).port,
    newEventId: countingEventIds(),
    watchVisibility: fakeVisibility().watch,
    ...overrides,
  };
}

function countingEventIds(): () => string {
  let made = 0;
  return () => {
    made += 1;
    return `event-${String(made)}`;
  };
}

interface Watcher {
  readonly onChange: (entries: readonly VisibilityEntry[]) => void;
  readonly elements: Set<Element>;
}

export interface FakeVisibility {
  readonly watch: WatchVisibility;
  observed(): Element[];
  watchersMade(): number;
  reveal(ratio: number): void;
}

export function fakeVisibility(): FakeVisibility {
  const watchers = new Set<Watcher>();
  let made = 0;
  return {
    watch: (onChange): VisibilityWatch => {
      made += 1;
      const watcher: Watcher = { onChange, elements: new Set() };
      watchers.add(watcher);
      return {
        observe: (element) => {
          watcher.elements.add(element);
        },
        disconnect: () => {
          watchers.delete(watcher);
        },
      };
    },
    observed: () => [...watchers].flatMap((watcher) => [...watcher.elements]),
    watchersMade: () => made,
    reveal: (ratio) => {
      for (const watcher of [...watchers]) {
        watcher.onChange(
          [...watcher.elements].map(() => ({
            intersectionRatio: ratio,
            isIntersecting: ratio > 0,
          })),
        );
      }
    },
  };
}
