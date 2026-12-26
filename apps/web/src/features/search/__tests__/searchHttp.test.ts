import { ContractError } from '@shared/failure';
import {
  findResponseFactory,
  findSectionFactory,
  foundItemFactory,
  searchHistoryItemFactory,
  searchHistoryResponseFactory,
  suggestionFactory,
  suggestResponseFactory,
} from '@testing/factories';
import { emptyReply, jsonReply } from '@testing/scriptedFetch';
import { API_BASE, httpSearchPorts } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const STATUS_OK = 200;
const BASE = API_BASE;
const PAGE_SIZE = 20;
const DURATION_SECONDS = 215;

describe('the search port over HTTP', () => {
  it('asks /v1/search with the typed words and reads the top result and the sections', async () => {
    const top = foundItemFactory.build({ kind: 'artist', title: 'Ada Artist', artists: [] });
    const song = foundItemFactory.build({
      album: 'Dawn',
      duration_seconds: DURATION_SECONDS,
      image_url: 'https://i.ytimg.com/first-light.jpg',
    });
    const body = findResponseFactory.build({
      top_result: top,
      sections: [findSectionFactory.build({ kind: 'track', has_more: true, items: [song] })],
    });
    const { script, search } = httpSearchPorts([jsonReply(STATUS_OK, body)]);

    const page = await search.search({
      q: 'first light',
      offset: 0,
      limit: PAGE_SIZE,
      searchId: null,
      kinds: [],
    });

    expect(script.requests[0]?.url).toBe(`${BASE}/v1/search?q=first+light`);
    expect(page.topResult).toMatchObject({ kind: 'artist', title: 'Ada Artist', subtitle: null });
    expect(page.sections).toEqual([expect.objectContaining({ kind: 'track', hasMore: true })]);
    expect(page.results).toEqual([page.topResult, page.sections[0]?.items[0]]);
    expect(page.sections[0]?.items[0]).toMatchObject({
      kind: 'track',
      title: 'First Light',
      subtitle: 'Ada Artist',
      album: 'Dawn',
      durationSeconds: DURATION_SECONDS,
      imageUrl: 'https://i.ytimg.com/first-light.jpg',
      sources: [{ provider: 'youtube', externalId: 'v1' }],
      links: [{ provider: 'youtube', url: 'https://music.youtube.com/watch?v=v1' }],
    });
    expect(page).toMatchObject({ hasMore: false, offset: 0, total: 2 });
  });

  it('keeps the search id the server sent, so the picks and the end of the search name it', async () => {
    const body = findResponseFactory.build({ search_id: '5ea2c41d-0000-4000-8000-0000000000aa' });
    const { search } = httpSearchPorts([jsonReply(STATUS_OK, body)]);

    const page = await search.search({
      q: 'first light',
      offset: 0,
      limit: PAGE_SIZE,
      searchId: null,
      kinds: [],
    });

    expect(page.searchId).toBe('5ea2c41d-0000-4000-8000-0000000000aa');
  });

  it('keys each found hit by the library and favourite keys the server sent', async () => {
    const artist = foundItemFactory.build({
      kind: 'artist',
      title: 'Ada Artist',
      artists: [],
      identity_key: 'ada artist',
      favorite_key: 'ada artist',
    });
    const song = foundItemFactory.build({
      identity_key: 'first light|ada artist',
      favorite_key: 'ada artist|first light',
    });
    const body = findResponseFactory.build({
      top_result: artist,
      sections: [findSectionFactory.build({ items: [song] })],
    });
    const { search } = httpSearchPorts([jsonReply(STATUS_OK, body)]);

    const page = await search.search({
      q: 'ada',
      offset: 0,
      limit: PAGE_SIZE,
      searchId: null,
      kinds: [],
    });

    expect(
      page.results.map(({ identityKey, favoriteKey }) => ({ identityKey, favoriteKey })),
    ).toEqual([
      { identityKey: 'ada artist', favoriteKey: 'ada artist' },
      { identityKey: 'first light|ada artist', favoriteKey: 'ada artist|first light' },
    ]);
  });

  it('marks a found song the listener saved with the owned track the server sent', async () => {
    const saved = foundItemFactory.build({ owned: { track_id: 'lib-1', status: 'ready' } });
    const other = foundItemFactory.build({ title: 'Second Light' });
    const body = findResponseFactory.build({
      top_result: saved,
      sections: [findSectionFactory.build({ items: [other] })],
    });
    const { search } = httpSearchPorts([jsonReply(STATUS_OK, body)]);

    const page = await search.search({
      q: 'first light',
      offset: 0,
      limit: PAGE_SIZE,
      searchId: null,
      kinds: [],
    });

    expect(
      page.results.map(({ inLibrary, ownedTrackId, ownedStatus }) => ({
        inLibrary,
        ownedTrackId,
        ownedStatus,
      })),
    ).toEqual([
      { inLibrary: true, ownedTrackId: 'lib-1', ownedStatus: 'ready' },
      { inLibrary: false, ownedTrackId: null, ownedStatus: null },
    ]);
  });

  it('keeps only the kinds it was asked for', async () => {
    const body = findResponseFactory.build({
      top_result: foundItemFactory.build({ kind: 'artist', title: 'Ada Artist' }),
      sections: [
        findSectionFactory.build({ kind: 'track', items: [foundItemFactory.build()] }),
        findSectionFactory.build({
          kind: 'album',
          items: [foundItemFactory.build({ kind: 'album', title: 'Dawn' })],
        }),
      ],
    });
    const { search } = httpSearchPorts([jsonReply(STATUS_OK, body)]);

    const page = await search.search({
      q: 'dawn',
      offset: 0,
      limit: 1,
      searchId: null,
      kinds: ['album'],
    });

    expect(page.topResult).toBeNull();
    expect(page.sections.map((section) => section.kind)).toEqual(['album']);
    expect(page.results.map((hit) => hit.title)).toEqual(['Dawn']);
  });

  it('reads a kind it does not know as a fallback, never as a known one', async () => {
    const { search } = httpSearchPorts([
      jsonReply(STATUS_OK, {
        ...findResponseFactory.build(),
        top_result: { ...foundItemFactory.build(), kind: 'podcast' },
      }),
    ]);

    const page = await search.search({
      q: 'x',
      offset: 0,
      limit: PAGE_SIZE,
      searchId: null,
      kinds: [],
    });

    expect(page.topResult).toMatchObject({ kind: 'other' });
  });

  it('drops an image address that is not http or https', async () => {
    const body = findResponseFactory.build({
      top_result: foundItemFactory.build({ image_url: 'javascript:alert(1)' }),
    });
    const { search } = httpSearchPorts([jsonReply(STATUS_OK, body)]);

    const page = await search.search({
      q: 'x',
      offset: 0,
      limit: PAGE_SIZE,
      searchId: null,
      kinds: [],
    });

    expect(page.topResult?.imageUrl).toBeNull();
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
      url: `${BASE}/v1/search/history`,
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

    expect(script.requests[0]?.url).toBe(`${BASE}/v1/search/history?limit=20`);
    expect(entries).toEqual([{ query: 'a b', executedAt: 'now' }]);
  });

  it('clears the history', async () => {
    const { script, search } = httpSearchPorts([emptyReply()]);

    await search.clearHistory();

    expect(script.requests[0]).toMatchObject({
      method: 'DELETE',
      url: `${BASE}/v1/search/history`,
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
