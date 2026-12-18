import { ContractError } from '@shared/failure';
import {
  discoverySearchResponseFactory,
  resultSectionFactory,
  searchHistoryItemFactory,
  searchHistoryResponseFactory,
  searchResultFactory,
  suggestionFactory,
  suggestResponseFactory,
} from '@testing/factories';
import { emptyReply, jsonReply } from '@testing/scriptedFetch';
import { API_BASE, httpSearchPorts } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const STATUS_OK = 200;
const BASE = API_BASE;
const PAGE_SIZE = 20;
const OFFSET = 20;
const DURATION = 215.5;
const OWNED_COUNT = 3;

describe('the search port over HTTP', () => {
  it('asks without saving history and reads the page, the owned fields and the sections', async () => {
    const owned = searchResultFactory.build({
      extras: {
        owned_track_id: 'lib-1',
        owned_acquisition_status: 'ready',
        duration: DURATION,
        featured_artists: [{ name: 'Bo', role: 'featured' }],
        owned_count: OWNED_COUNT,
      },
    });
    const body = discoverySearchResponseFactory.build({
      results: [owned],
      top_result: owned,
      sections: [resultSectionFactory.build({ has_more: true, items: [owned] })],
      has_more: true,
      corrected_query: 'beatles',
      original_query: 'beatels',
    });
    const { script, search } = httpSearchPorts([jsonReply(STATUS_OK, body)]);

    const page = await search.search({
      q: 'first light',
      offset: OFFSET,
      limit: PAGE_SIZE,
      searchId: 's-1',
      kinds: ['album'],
    });

    expect(script.requests[0]?.url).toBe(
      `${BASE}/v1/discovery/search?q=first+light&kinds=album&limit=20&offset=20&save_history=false&search_id=s-1`,
    );
    expect(page.hasMore).toBe(true);
    expect(page.correctedQuery).toBe('beatles');
    expect(page.sections[0]).toMatchObject({ kind: 'track', hasMore: true });
    expect(page.results[0]).toMatchObject({
      kind: 'track',
      identityKey: 'id-1',
      ownedTrackId: 'lib-1',
      ownedStatus: 'ready',
      durationSeconds: DURATION,
      featuredArtists: [{ name: 'Bo', role: 'featured' }],
      ownedCount: OWNED_COUNT,
      sources: [{ provider: 'deezer', externalId: '100' }],
    });
  });

  it('reads a kind or status it does not know as a fallback, never as a known one', async () => {
    const newerServerResult = {
      ...searchResultFactory.build(),
      kind: 'podcast',
      extras: { owned_track_id: 'lib-1', owned_acquisition_status: 'paused' },
    };
    const { search } = httpSearchPorts([
      jsonReply(STATUS_OK, {
        ...discoverySearchResponseFactory.build(),
        results: [newerServerResult],
      }),
    ]);

    const page = await search.search({
      q: 'x',
      offset: 0,
      limit: PAGE_SIZE,
      searchId: null,
      kinds: [],
    });

    expect(page.results[0]).toMatchObject({ kind: 'other', ownedStatus: 'unknown' });
  });

  it('reads a playlist result as a playlist', async () => {
    const { search } = httpSearchPorts([
      jsonReply(
        STATUS_OK,
        discoverySearchResponseFactory.build({
          results: [searchResultFactory.build({ kind: 'playlist' })],
        }),
      ),
    ]);

    const page = await search.search({
      q: 'x',
      offset: 0,
      limit: PAGE_SIZE,
      searchId: null,
      kinds: [],
    });

    expect(page.results[0]?.kind).toBe('playlist');
  });

  it('drops an image address that is not http or https', async () => {
    const body = discoverySearchResponseFactory.build({
      results: [searchResultFactory.build({ image_url: 'javascript:alert(1)' })],
    });
    const { search } = httpSearchPorts([jsonReply(STATUS_OK, body)]);

    const page = await search.search({
      q: 'x',
      offset: 0,
      limit: PAGE_SIZE,
      searchId: null,
      kinds: [],
    });

    expect(page.results[0]?.imageUrl).toBeNull();
  });

  it('refuses a reply that is not a search page, naming the field', async () => {
    const { search } = httpSearchPorts([jsonReply(STATUS_OK, { query: 3 })]);

    const failure = await search
      .search({ q: 'x', offset: 0, limit: PAGE_SIZE, searchId: null, kinds: [] })
      .catch((error: unknown) => error);

    expect(failure).toBeInstanceOf(ContractError);
    expect(failure).toMatchObject({ at: 'search.query' });
  });

  it('records a search in the history with its query', async () => {
    const { script, search } = httpSearchPorts([emptyReply()]);

    await search.recordHistory('a b');

    expect(script.requests[0]).toMatchObject({
      method: 'POST',
      url: `${BASE}/v1/discovery/search-history`,
      body: { query: 'a b' },
    });
  });

  it('lists the last twenty searches', async () => {
    const { script, search } = httpSearchPorts([
      jsonReply(
        STATUS_OK,
        searchHistoryResponseFactory.build({
          items: [searchHistoryItemFactory.build({ query: 'a b', executed_at: 'now' })],
          total: 1,
        }),
      ),
    ]);

    const entries = await search.listHistory();

    expect(script.requests[0]?.url).toBe(`${BASE}/v1/discovery/search-history?limit=20`);
    expect(entries).toEqual([{ query: 'a b', executedAt: 'now' }]);
  });

  it('clears the history', async () => {
    const { script, search } = httpSearchPorts([emptyReply()]);

    await search.clearHistory();

    expect(script.requests[0]).toMatchObject({
      method: 'DELETE',
      url: `${BASE}/v1/discovery/search-history`,
    });
  });

  it('asks for eight suggestions for what is typed', async () => {
    const { script, search } = httpSearchPorts([
      jsonReply(
        STATUS_OK,
        suggestResponseFactory.build({ suggestions: [suggestionFactory.build({ text: 'Ada' })] }),
      ),
    ]);

    const suggestions = await search.suggest('ad a');

    expect(script.requests[0]?.url).toBe(`${BASE}/v1/discovery/suggest?q=ad+a&limit=8`);
    expect(suggestions).toEqual([{ text: 'Ada', kind: 'artist' }]);
  });
});

describe('what a search asks the server', () => {
  it('asks the first page of every kind with no offset or kinds', async () => {
    const { script, search } = httpSearchPorts([
      jsonReply(STATUS_OK, discoverySearchResponseFactory.build()),
    ]);

    await search.search({
      q: 'dawn',
      offset: 0,
      limit: PAGE_SIZE,
      searchId: null,
      kinds: [],
    });

    expect(script.requests[0]?.url).toBe(
      `${BASE}/v1/discovery/search?q=dawn&limit=20&save_history=false`,
    );
  });

  it('joins several kinds with commas', async () => {
    const { script, search } = httpSearchPorts([
      jsonReply(STATUS_OK, discoverySearchResponseFactory.build()),
    ]);

    await search.search({
      q: 'dawn',
      offset: 0,
      limit: PAGE_SIZE,
      searchId: null,
      kinds: ['artist', 'track'],
    });

    expect(script.requests[0]?.url).toContain('kinds=artist%2Ctrack');
  });
});
