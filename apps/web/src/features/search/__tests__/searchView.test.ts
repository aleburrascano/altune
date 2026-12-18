import {
  announcement,
  completenessOf,
  correctionOf,
  layoutOf,
  resultsOf,
  viewOf,
} from '@features/search/core/searchView';
import { strings } from '@generated/strings';
import { hitOf, pageOf } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const FOUND = pageOf({ results: [hitOf()] });
const FIVE = 5;

describe('which state the search screen is in', () => {
  it('is idle until the query is long enough', () => {
    expect(viewOf({ query: 'a', pending: false, failed: false, pages: undefined })).toBe('idle');
  });

  it('loads, then fails, when there is no data yet', () => {
    expect(viewOf({ query: 'ab', pending: true, failed: false, pages: undefined })).toBe('loading');
    expect(viewOf({ query: 'ab', pending: false, failed: true, pages: undefined })).toBe('error');
  });

  it('keeps showing results when a refresh fails', () => {
    expect(viewOf({ query: 'ab', pending: false, failed: true, pages: [FOUND] })).toBe('results');
  });

  it('keeps showing results while more are still coming', () => {
    expect(viewOf({ query: 'ab', pending: true, failed: false, pages: [FOUND] })).toBe('results');
  });

  it('says empty only when every page is empty', () => {
    expect(viewOf({ query: 'ab', pending: false, failed: false, pages: [pageOf()] })).toBe('empty');
    expect(viewOf({ query: 'ab', pending: false, failed: false, pages: [pageOf(), FOUND] })).toBe(
      'results',
    );
  });
});

describe('what the screen says about a search answer', () => {
  it('offers a correction only when the server sent both texts', () => {
    expect(correctionOf(pageOf({ correctedQuery: 'beatles', originalQuery: 'beatels' }))).toEqual({
      corrected: 'beatles',
      original: 'beatels',
    });
    expect(correctionOf(pageOf({ correctedQuery: 'beatles' }))).toBeNull();
    expect(correctionOf(pageOf({ correctedQuery: '', originalQuery: 'x' }))).toBeNull();
    expect(correctionOf(undefined)).toBeNull();
  });

  it('offers no correction without the corrected text or with an empty original', () => {
    expect(correctionOf(pageOf({ originalQuery: 'beatels' }))).toBeNull();
    expect(correctionOf(pageOf({ correctedQuery: 'beatles', originalQuery: '' }))).toBeNull();
  });

  it('is loading while the first page is still coming, and empty once it came empty', () => {
    expect(viewOf({ query: 'dawn', pending: true, failed: false, pages: [] })).toBe('loading');
    expect(viewOf({ query: 'dawn', pending: false, failed: false, pages: [] })).toBe('empty');
  });

  it('has no source notes before the first page, and one per source that did not answer', () => {
    const page = pageOf({
      results: [hitOf()],
      providers: [
        { provider: 'deezer', status: 'ok' },
        { provider: 'itunes', status: 'timeout' },
      ],
    });

    expect(layoutOf('results', 'all', []).providerNotice).toBeNull();
    expect(layoutOf('results', 'all', [page]).providerNotice?.notes).toEqual([
      strings.search.provider.timeout.failed({ provider: strings.search.provider.itunes.title }),
    ]);
  });

  it('announces nothing while idle', () => {
    expect(announcement('idle', 0, 'complete')).toBe('');
  });

  it('flattens pages in server order and filters only by kind', () => {
    const album = hitOf({ kind: 'album', title: 'Dawn' });
    const pages = [
      pageOf({ results: [hitOf(), album] }),
      pageOf({ results: [hitOf({ title: 'B' })] }),
    ];

    expect(resultsOf(pages).map((hit) => hit.title)).toEqual(['First Light', 'Dawn', 'B']);
    expect(layoutOf('results', 'album', pages).ofKind).toEqual([album]);
  });

  it('announces the count, and that results may be missing', () => {
    expect(announcement('results', 1, 'complete')).toBe('1 result');
    expect(announcement('results', FIVE, 'incomplete')).toBe(
      '5 results. Some results may be missing',
    );
    expect(announcement('empty', 0, 'complete')).toBe('No matches');
    expect(announcement('error', 0, 'complete')).toBe('Search failed');
    expect(announcement('loading', 0, 'complete')).toBe('');
    expect(completenessOf(pageOf({ partial: true }))).toBe('incomplete');
    expect(completenessOf(undefined)).toBe('complete');
  });
});

describe('how the results are laid out', () => {
  const album = hitOf({ kind: 'album', title: 'Dawn' });
  const pages = [pageOf({ results: [hitOf(), album] })];

  it('shows the overview, the chips and a visible count for all results', () => {
    expect(layoutOf('results', 'all', pages)).toEqual({
      announceVisibly: true,
      chips: true,
      overview: true,
      plainList: true,
      kind: null,
      ofKind: [],
      unreleasedFull: false,
      providerNotice: null,
    });
  });

  it('shows only the results of the chosen kind, and no overview', () => {
    const layout = layoutOf('results', 'album', pages);
    expect(layout.overview).toBe(false);
    expect(layout.announceVisibly).toBe(false);
    expect(layout.kind).toBe('album');
    expect(layout.ofKind).toEqual([album]);
  });

  it('shows the full unreleased list for the unreleased chip', () => {
    const layout = layoutOf('results', 'unreleased', pages);
    expect(layout.kind).toBeNull();
    expect(layout.unreleasedFull).toBe(true);
    expect(layout.overview).toBe(false);
  });

  it('hides the chips and the overview while the first page loads', () => {
    const layout = layoutOf('loading', 'all', []);
    expect(layout.chips).toBe(false);
    expect(layout.overview).toBe(false);
    expect(layout.plainList).toBe(false);
    expect(layout.announceVisibly).toBe(false);
  });

  it('lists the results plainly only when the server sent no sections and no top result', () => {
    const top = pageOf({ results: [album], topResult: album });
    expect(layoutOf('results', 'all', [top]).plainList).toBe(false);
  });

  it('notes a partial answer and each provider that failed, only with results', () => {
    const partial = [pageOf({ results: [album], partial: true })];
    expect(layoutOf('results', 'all', partial).providerNotice).toEqual({
      partial: true,
      notes: [],
    });
    expect(layoutOf('empty', 'all', [pageOf({ partial: true })]).providerNotice).toBeNull();
  });
});
