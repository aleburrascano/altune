import type {
  DetailPort,
  FavoritesPort,
  LibraryPort,
  SearchPort,
  SearchPorts,
} from '@features/search';
import { HTTP_SERVER_ERROR_STATUS } from '@shared/failure';
import {
  albumPageResponseFactory,
  artistPageResponseFactory,
  errorBodyFactory,
  favoriteDtoFactory,
  favoritesResponseFactory,
  findResponseFactory,
  foundItemFactory,
  listTracksResponseFactory,
  problemFactory,
  searchHistoryResponseFactory,
  trackDtoFactory,
  unreleasedResponseFactory,
  unreleasedSearchResponseFactory,
} from '@testing/factories';
import type { ScriptedReply } from '@testing/scriptedFetch';
import { emptyReply, jsonReply } from '@testing/scriptedFetch';
import {
  albumPageOf,
  artistPageOf,
  fakeSearchPorts,
  hitOf,
  httpSearchPorts,
  libraryPageOf,
  pageOf,
} from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

type Ports = Pick<SearchPorts, 'search' | 'detail' | 'favorites' | 'library'>;

interface FakePatch {
  readonly search?: Partial<SearchPort>;
  readonly detail?: Partial<DetailPort>;
  readonly favorites?: Partial<FavoritesPort>;
  readonly library?: Partial<LibraryPort>;
}

interface ContractCase {
  readonly name: string;
  readonly wire: readonly ScriptedReply[];
  readonly fake?: FakePatch;
  readonly act: (ports: Ports) => Promise<unknown>;
  readonly expected: unknown;
}

interface FailureCase {
  readonly name: string;
  readonly fake: FakePatch;
  readonly act: (ports: Ports) => Promise<unknown>;
}

const STATUS_OK = 200;
const STATUS_CREATED = 201;
const FOUND_SEARCH_ID = '5ea2c41d-0000-4000-8000-0000000000bb';
const SOURCE = { provider: 'deezer', externalId: '1' };
const CHANNEL_SOURCE = { provider: 'youtube', externalId: 'UCr_iyUANcn9OX_yy9piYoLw' };
const ALBUM_SOURCE = { provider: 'youtube', externalId: 'MPREb_dawnAlbum01' };
const HTTP_NOT_FOUND = 404;
const REQUEST = { q: 'dawn', offset: 0, limit: 20, searchId: null, kinds: [] } as const;
const ALBUM_FILTER = { by: 'album', identityKey: 'album-key' } as const;
const FAVORITE_REF = {
  kind: 'track',
  title: 'First Light',
  subtitle: 'Ada Artist',
  imageUrl: null,
  source: null,
} as const;
const NEW_TRACK = {
  title: 'First Light',
  artist: 'Ada Artist',
  album: null,
  artworkUrl: null,
  durationSeconds: null,
  isrc: null,
  genre: null,
  year: null,
  trackNumber: null,
  mbid: null,
  explicit: null,
  featuredArtists: [],
  sources: [SOURCE],
} as const;
const DOWN = new Error('down');
const FOUND_HIT = hitOf({
  identityKey: 'first light|ada artist',
  favoriteKey: 'ada artist|first light',
  explicit: false,
  sources: [{ provider: 'youtube', externalId: 'v1' }],
  links: [{ provider: 'youtube', url: 'https://music.youtube.com/watch?v=v1' }],
});

function fakePorts(patch: FakePatch = {}): Ports {
  const base = fakeSearchPorts();
  return {
    search: { ...base.search, ...patch.search },
    detail: { ...base.detail, ...patch.detail },
    favorites: { ...base.favorites, ...patch.favorites },
    library: { ...base.library, ...patch.library },
  };
}

function rejecting(): Promise<never> {
  return Promise.reject(DOWN);
}

const CASES: readonly ContractCase[] = [
  {
    name: 'an empty search is a page with nothing in it, no more, and the search id the server sent',
    wire: [jsonReply(STATUS_OK, findResponseFactory.build({ search_id: FOUND_SEARCH_ID }))],
    fake: {
      search: {
        search: () => Promise.resolve(pageOf({ searchId: FOUND_SEARCH_ID })),
      },
    },
    act: (ports) => ports.search.search(REQUEST),
    expected: pageOf({ searchId: FOUND_SEARCH_ID }),
  },
  {
    name: 'a found result reads as the hit the fakes build',
    wire: [
      jsonReply(STATUS_OK, findResponseFactory.build({ top_result: foundItemFactory.build() })),
    ],
    fake: {
      search: {
        search: () => Promise.resolve(pageOf({ results: [FOUND_HIT] })),
      },
    },
    act: async (ports) => (await ports.search.search(REQUEST)).results,
    expected: [FOUND_HIT],
  },
  {
    name: 'no recent searches is an empty list',
    wire: [jsonReply(STATUS_OK, searchHistoryResponseFactory.build())],
    act: (ports) => ports.search.listHistory(),
    expected: [],
  },
  {
    name: 'recording a search answers nothing',
    wire: [emptyReply()],
    act: (ports) => ports.search.recordHistory('dawn'),
    expected: undefined,
  },
  {
    name: 'clearing the history answers nothing',
    wire: [emptyReply()],
    act: (ports) => ports.search.clearHistory(),
    expected: undefined,
  },
  {
    name: 'no unreleased match is an empty list',
    wire: [jsonReply(STATUS_OK, unreleasedSearchResponseFactory.build())],
    act: (ports) => ports.search.searchUnreleased('dawn'),
    expected: [],
  },
  {
    name: 'an album with no tracks is the album and an empty track list',
    wire: [jsonReply(STATUS_OK, albumPageResponseFactory.build())],
    act: (ports) => ports.detail.albumPage(ALBUM_SOURCE),
    expected: albumPageOf(),
  },
  {
    name: 'an album the server has no page for is no page',
    wire: [
      jsonReply(
        HTTP_NOT_FOUND,
        problemFactory.build({ code: 'discovery.content_unserved', status: HTTP_NOT_FOUND }),
      ),
    ],
    fake: { detail: { albumPage: () => Promise.resolve(null) } },
    act: (ports) => ports.detail.albumPage(ALBUM_SOURCE),
    expected: null,
  },
  {
    name: 'an artist with nothing is a page with no sections',
    wire: [jsonReply(STATUS_OK, artistPageResponseFactory.build())],
    act: (ports) => ports.detail.artistPage(SOURCE),
    expected: artistPageOf(),
  },
  {
    name: 'no unreleased tracks of an artist is an empty list, not pending',
    wire: [jsonReply(STATUS_OK, unreleasedResponseFactory.build())],
    act: (ports) => ports.detail.artistUnreleased(CHANNEL_SOURCE, '', null),
    expected: { items: [], count: 0, pending: false },
  },
  {
    name: 'no library tracks is an empty page with no more',
    wire: [jsonReply(STATUS_OK, listTracksResponseFactory.build())],
    act: (ports) => ports.detail.libraryTracks(ALBUM_FILTER),
    expected: libraryPageOf(),
  },
  {
    name: 'a wrong-album report answers nothing',
    wire: [emptyReply()],
    act: (ports) =>
      ports.detail.reportWrongAlbum({
        eventId: 'event-1',
        searchId: null,
        kind: 'track',
        provider: null,
        externalId: null,
        resultSignature: null,
      }),
    expected: undefined,
  },
  {
    name: 'no favourites is an empty list with a total of zero',
    wire: [jsonReply(STATUS_OK, favoritesResponseFactory.build())],
    act: (ports) => ports.favorites.list(),
    expected: { items: [], total: 0 },
  },
  {
    name: 'a favourite with no source is listed with its key and words',
    wire: [
      jsonReply(
        STATUS_OK,
        favoritesResponseFactory.build({ items: [favoriteDtoFactory.build()], total: 1 }),
      ),
    ],
    fake: {
      favorites: {
        list: () => Promise.resolve({ items: [{ key: 'fav-1', ...FAVORITE_REF }], total: 1 }),
      },
    },
    act: (ports) => ports.favorites.list(),
    expected: { items: [{ key: 'fav-1', ...FAVORITE_REF }], total: 1 },
  },
  {
    name: 'adding a favourite answers nothing',
    wire: [emptyReply()],
    act: (ports) => ports.favorites.add(FAVORITE_REF),
    expected: undefined,
  },
  {
    name: 'removing a favourite answers nothing',
    wire: [emptyReply()],
    act: (ports) => ports.favorites.remove(FAVORITE_REF),
    expected: undefined,
  },
  {
    name: 'a saved track answers its new id and status',
    wire: [
      jsonReply(
        STATUS_CREATED,
        trackDtoFactory.build({ id: 'track-1', acquisition_status: 'pending' }),
      ),
    ],
    fake: {
      library: { addTrack: () => Promise.resolve({ id: 'track-1', status: 'pending' }) },
    },
    act: (ports) => ports.library.addTrack(NEW_TRACK),
    expected: { id: 'track-1', status: 'pending' },
  },
];

const FAILURES: readonly FailureCase[] = [
  {
    name: 'a failed search',
    fake: { search: { search: rejecting } },
    act: (ports) => ports.search.search(REQUEST),
  },
  {
    name: 'a failed album page',
    fake: { detail: { albumPage: rejecting } },
    act: (ports) => ports.detail.albumPage(ALBUM_SOURCE),
  },
  {
    name: 'a failed favourite change',
    fake: { favorites: { add: rejecting } },
    act: (ports) => ports.favorites.add(FAVORITE_REF),
  },
  {
    name: 'a failed save',
    fake: { library: { addTrack: rejecting } },
    act: (ports) => ports.library.addTrack(NEW_TRACK),
  },
];

function serverDown(): Response {
  return jsonReply(
    HTTP_SERVER_ERROR_STATUS,
    errorBodyFactory.build({ code: HTTP_SERVER_ERROR_STATUS }),
  );
}

describe.each([
  ['the fake ports', (contract: ContractCase) => fakePorts(contract.fake)],
  ['the HTTP adapters', (contract: ContractCase) => httpSearchPorts(contract.wire)],
])('the search ports contract: %s', (_subject, portsFor) => {
  it.each(CASES.map((contract) => [contract.name, contract] as const))(
    '%s',
    async (_name, contract) => {
      const ports = portsFor(contract);

      const answer = await contract.act(ports);

      expect(answer).toEqual(contract.expected);
    },
  );
});

describe.each([
  ['the fake ports', (failure: FailureCase) => fakePorts(failure.fake)],
  ['the HTTP adapters', () => httpSearchPorts([serverDown()])],
])('the search ports contract when the server fails: %s', (_subject, portsFor) => {
  it.each(FAILURES.map((failure) => [failure.name, failure] as const))(
    '%s rejects',
    async (_name, failure) => {
      const ports = portsFor(failure);

      const answer = failure.act(ports);

      await expect(answer).rejects.toBeInstanceOf(Error);
    },
  );
});

const ANY_INPUT = {
  ...REQUEST,
  ...SOURCE,
  ...ALBUM_FILTER,
  ...FAVORITE_REF,
  kind: 'track',
  mbid: null,
  eventId: 'event-1',
} as const;

const INPUTS_BY_METHOD: Readonly<Record<string, readonly unknown[]>> = {
  suggest: ['dawn'],
  recordHistory: ['dawn'],
  listHistory: [],
  clearHistory: [],
  searchUnreleased: ['dawn'],
  artistUnreleased: [CHANNEL_SOURCE, 'dawn', 1],
  list: [],
  addTrack: [NEW_TRACK],
};

describe('the search ports ask the server', () => {
  it('no method of the HTTP adapters asks an old /v1/discovery path', async () => {
    const ports = httpSearchPorts([]);
    const asked = [ports.search, ports.detail, ports.favorites, ports.library].flatMap((port) =>
      Object.entries(port).map(async ([name, method]: readonly [string, unknown]) => {
        if (typeof method !== 'function') return undefined;
        const answer: unknown = Reflect.apply(method, port, INPUTS_BY_METHOD[name] ?? [ANY_INPUT]);
        return answer;
      }),
    );

    const settled = await Promise.allSettled(asked);

    const urls = ports.script.requests.map((request) => request.url);
    expect(urls).toHaveLength(settled.length);
    expect(urls.filter((url) => url.includes('/v1/discovery'))).toEqual([]);
  });
});
