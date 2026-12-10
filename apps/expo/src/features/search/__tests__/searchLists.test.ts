import { toHistoryEntries, toSuggestionRows } from '@features/search/core/searchLists';

describe('toHistoryEntries()', () => {
  it('keys each entry by its normalised query and shows the typed query', () => {
    expect(
      toHistoryEntries([
        { query: 'Radio Head', query_norm: 'radio head', executed_at: '2026-01-01T00:00:00Z' },
      ]),
    ).toEqual([{ key: 'radio head', query: 'Radio Head' }]);
  });

  it('returns nothing for no history', () => {
    expect(toHistoryEntries([])).toEqual([]);
  });
});

describe('toSuggestionRows()', () => {
  it('keeps the text and kind and drops the rest', () => {
    expect(toSuggestionRows([{ text: 'radiohead', kind: 'artist', popularity: 5 }])).toEqual([
      { text: 'radiohead', kind: 'artist' },
    ]);
  });
});
