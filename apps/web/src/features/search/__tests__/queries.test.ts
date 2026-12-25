import type { DetailPort, SearchPort } from '@features/search';
import type { RowSource } from '@features/search/core/queries';
import {
  albumPageOptions,
  artistUnreleasedOptions,
  enrichmentOptions,
  historyOptions,
  resolveHitOptions,
  searchHistoryChanged,
  searchKeys,
  searchResultsOptions,
  trackChanged,
} from '@features/search/core/queries';
import type { SearchPage } from '@features/search/core/resultPage';
import type { SearchRequest } from '@features/search/ports/searchPorts';
import type { QueryKey } from '@tanstack/react-query';
import { InfiniteQueryObserver, QueryClient, QueryObserver } from '@tanstack/react-query';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { albumPageOf, fakeSearchPorts, hitListOf, hitOf, pageOf } from '@testing/searchFakes';
import { afterEach, describe, expect, it, vi } from 'vitest';

const SAME_QUERY = 'first light ada artist';
const PAGE_SIZE = 20;
const RAIL_LIMIT = 20;
const LAST_OFFSET = 200;
const POLL_MS = 5_000;
const QUIET_POLLS = 3;
const TWO_ASKS = 2;
const RETRY_WINDOW_MS = 60_000;
const LOOKUP = { kind: 'album', title: 'Dawn', subtitle: 'Ada', mbid: null } as const;
const FIRST_PAGE = { offset: 0, searchId: null };
const SOURCE = { provider: 'deezer', externalId: '1' };
const ALBUM_SOURCE = { provider: 'youtube', externalId: 'MPREb_dawnAlbum01' };
const PENDING_HIT = hitOf({ ownedTrackId: 'lib-1', ownedStatus: 'pending' });

function recordingSearch(pages: readonly SearchPage[]) {
  const requests: SearchRequest[] = [];
  const port: SearchPort = {
    ...fakeSearchPorts().search,
    search: (request) => {
      requests.push(request);
      return Promise.resolve(pages[requests.length - 1] ?? pageOf());
    },
  };
  return { port, requests };
}

describe('finding the result of a detail page again', () => {
  it('keeps two results with the same title and artist apart', async () => {
    const first = hitOf({ sources: [{ provider: 'deezer', externalId: '1' }] });
    const second = hitOf({ sources: [{ provider: 'deezer', externalId: '2' }] });
    const ports = fakeSearchPorts();
    const search = {
      ...ports.search,
      search: () => Promise.resolve(pageOf({ results: [first, second] })),
    };
    const client = new QueryClient();

    const one = await client.fetchQuery(
      resolveHitOptions(search, 'track', { provider: 'deezer', externalId: '1' }, SAME_QUERY),
    );
    const two = await client.fetchQuery(
      resolveHitOptions(search, 'track', { provider: 'deezer', externalId: '2' }, SAME_QUERY),
    );

    expect(one?.sources[0]?.externalId).toBe('1');
    expect(two?.sources[0]?.externalId).toBe('2');
  });

  it('asks for the kind of the page only, and never picks a result of another kind', async () => {
    const artist = hitOf({ kind: 'artist', sources: [SOURCE] });
    const { port, requests } = recordingSearch([pageOf({ results: [artist] })]);

    const found = await new QueryClient().fetchQuery(
      resolveHitOptions(port, 'album', SOURCE, SAME_QUERY),
    );

    expect(found).toBeNull();
    expect(requests).toEqual([
      { q: SAME_QUERY, offset: 0, limit: PAGE_SIZE, searchId: null, kinds: ['album'] },
    ]);
  });
});

describe('the pages of a search', () => {
  it('asks for twenty results of every kind, then the next page where the last one stopped', async () => {
    const first = pageOf({ hasMore: true, searchId: 's-1', results: [hitOf(), hitOf()] });
    const { port, requests } = recordingSearch([first, pageOf()]);

    await new QueryClient().fetchInfiniteQuery({ ...searchResultsOptions(port, 'dawn'), pages: 2 });

    expect(requests).toEqual([
      { q: 'dawn', offset: 0, limit: PAGE_SIZE, searchId: null, kinds: [] },
      { q: 'dawn', offset: 2, limit: PAGE_SIZE, searchId: 's-1', kinds: [] },
    ]);
  });

  it('stops when the server has no more or sent an empty page', () => {
    const { getNextPageParam } = searchResultsOptions(recordingSearch([]).port, 'dawn');
    const more = pageOf({ hasMore: true, results: [hitOf()] });

    expect(
      getNextPageParam(pageOf({ results: [hitOf()] }), [more], FIRST_PAGE, []),
    ).toBeUndefined();
    expect(getNextPageParam(pageOf({ hasMore: true }), [more], FIRST_PAGE, [])).toBeUndefined();
    expect(getNextPageParam(more, [more], FIRST_PAGE, [])).toEqual({
      offset: 1,
      searchId: 'search-1',
    });
  });

  it('asks for no page past offset 200, the last one the server accepts', () => {
    const { getNextPageParam } = searchResultsOptions(recordingSearch([]).port, 'dawn');
    const fullPage = Array.from({ length: PAGE_SIZE }, () => hitOf());
    const reachesTheEnd = pageOf({
      hasMore: true,
      offset: LAST_OFFSET - PAGE_SIZE,
      results: fullPage,
    });
    const atTheEnd = pageOf({ hasMore: true, offset: LAST_OFFSET, results: fullPage });

    expect(getNextPageParam(reachesTheEnd, [reachesTheEnd], FIRST_PAGE, [])).toEqual({
      offset: LAST_OFFSET,
      searchId: 'search-1',
    });
    expect(getNextPageParam(atTheEnd, [atTheEnd], FIRST_PAGE, [])).toBeUndefined();
  });
});

describe('asking again while something downloads', () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it('asks the results again every five seconds only while a result is downloading', async () => {
    vi.useFakeTimers();
    const { port, requests } = recordingSearch([
      pageOf({ results: [PENDING_HIT] }),
      pageOf({ results: [hitOf()] }),
    ]);
    const observer = new InfiniteQueryObserver(
      new QueryClient(),
      searchResultsOptions(port, 'dawn'),
    );

    const stop = observer.subscribe(() => undefined);
    await vi.advanceTimersByTimeAsync(0);
    const first = requests.length;
    await vi.advanceTimersByTimeAsync(POLL_MS);
    const afterPoll = requests.length;
    await vi.advanceTimersByTimeAsync(POLL_MS * QUIET_POLLS);
    stop();

    expect([first, afterPoll, requests.length]).toEqual([1, TWO_ASKS, TWO_ASKS]);
  });

  it('asks the album page again every five seconds only while a track is downloading', async () => {
    vi.useFakeTimers();
    const answers = [albumPageOf({ tracks: [PENDING_HIT] }), albumPageOf({ tracks: [hitOf()] })];
    const asked: number[] = [];
    const detail: DetailPort = {
      ...fakeSearchPorts().detail,
      albumPage: () => {
        asked.push(asked.length);
        return Promise.resolve(answers[asked.length - 1] ?? null);
      },
    };
    const observer = new QueryObserver(new QueryClient(), albumPageOptions(detail, ALBUM_SOURCE));

    const stop = observer.subscribe(() => undefined);
    await vi.advanceTimersByTimeAsync(0);
    const first = asked.length;
    await vi.advanceTimersByTimeAsync(POLL_MS);
    const afterPoll = asked.length;
    await vi.advanceTimersByTimeAsync(POLL_MS * QUIET_POLLS);
    stop();

    expect([first, afterPoll, asked.length]).toEqual([1, TWO_ASKS, TWO_ASKS]);
  });
});

describe('the enrichment of a detail page', () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it('asks MusicBrainz and Deezer once each, and does not try again when they fail', async () => {
    vi.useFakeTimers();
    const asked: string[] = [];
    const detail: DetailPort = {
      ...fakeSearchPorts().detail,
      releaseFacts: () => {
        asked.push('musicbrainz');
        return Promise.reject(new Error('down'));
      },
      credits: () => {
        asked.push('deezer');
        return Promise.reject(new Error('down'));
      },
    };
    const options = enrichmentOptions(detail, LOOKUP);
    const client = new QueryClient();
    const observers = [
      new QueryObserver(client, options.releaseFacts),
      new QueryObserver(client, options.credits),
    ];

    const stops = observers.map((observer) => observer.subscribe(() => undefined));
    await vi.advanceTimersByTimeAsync(RETRY_WINDOW_MS);
    stops.forEach((stop) => {
      stop();
    });

    expect(asked).toEqual(['musicbrainz', 'deezer']);
  });
});

describe("an artist's unreleased songs", () => {
  it('asks the full list on its own, after the rail asked for twenty', async () => {
    const limits: (number | null)[] = [];
    const detail: DetailPort = {
      ...fakeSearchPorts().detail,
      artistUnreleased: (_source, _q, limit) => {
        limits.push(limit);
        return Promise.resolve({ items: [], count: 0, pending: false });
      },
    };
    const client = new QueryClient();

    await client.fetchQuery(artistUnreleasedOptions(detail, ALBUM_SOURCE, '', RAIL_LIMIT));
    await client.fetchQuery(artistUnreleasedOptions(detail, ALBUM_SOURCE, '', null));

    expect(limits).toEqual([RAIL_LIMIT, null]);
  });
});

describe('the search history', () => {
  it('is asked again once a caller says it changed', async () => {
    const client = new QueryClient();
    const options = historyOptions(fakeSearchPorts().search);
    const results = searchResultsOptions(fakeSearchPorts().search, 'dawn');
    client.setQueryData(options.queryKey, []);
    client.setQueryData(results.queryKey, { pages: [pageOf()], pageParams: [FIRST_PAGE] });

    await searchHistoryChanged(client);

    expect(client.getQueryState(options.queryKey)?.isInvalidated).toBe(true);
    expect(client.getQueryState(results.queryKey)?.isInvalidated).toBe(false);
  });
});

const CATALOGUE: readonly QueryKey[] = [
  searchKeys.results('results'),
  searchKeys.resolve('track', SOURCE, 'first light'),
  searchKeys.albumTracks(SOURCE),
  searchKeys.related(SOURCE),
  searchKeys.artistContent(SOURCE),
];
const UNRELEASED: readonly QueryKey[] = [
  searchKeys.unreleased('results'),
  [...searchKeys.artistUnreleased(SOURCE), 'first light'],
];
const OTHERS: readonly QueryKey[] = [
  searchKeys.suggestions('results'),
  searchKeys.history,
  searchKeys.favorites,
  searchKeys.library({ by: 'artist', identityKey: 'ada' }),
];

async function changeWhileReading(queryKey: QueryKey, shownIn: RowSource) {
  const queries = new QueryClient();
  const secondRead = deferred<string>();
  let reads = 0;
  const observer = new QueryObserver(queries, {
    queryKey,
    queryFn: () => {
      reads += 1;
      return reads === 1 ? 'before' : secondRead.promise;
    },
  });
  observer.subscribe(() => undefined);
  await flushPromises();
  let isDone = false;
  const change = trackChanged(queries, shownIn).then(() => {
    isDone = true;
  });
  await flushPromises();
  const wasDoneBeforeTheRead = isDone;
  secondRead.resolve('after');
  await change;
  return { reads, wasDoneBeforeTheRead };
}

describe('a changed track', () => {
  it.each([
    ...CATALOGUE.map((key) => ['catalogue', key] as const),
    ...UNRELEASED.map((key) => ['unreleased', key] as const),
  ])('waits, for a row of the %s, until %j is read again', async (shownIn, key) => {
    expect(await changeWhileReading(key, shownIn)).toEqual({
      reads: 2,
      wasDoneBeforeTheRead: false,
    });
  });

  it.each([
    ...[...UNRELEASED, ...OTHERS].map((key) => ['catalogue', key] as const),
    ...[...CATALOGUE, ...OTHERS].map((key) => ['unreleased', key] as const),
  ])('reads again without waiting, for a row of the %s, %j', async (shownIn, key) => {
    expect(await changeWhileReading(key, shownIn)).toEqual({
      reads: 2,
      wasDoneBeforeTheRead: true,
    });
  });
});
