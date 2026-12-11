import {
  committableQuery,
  isSearchableQuery,
  MAX_QUERY_LENGTH,
} from '@features/search/core/searchQuery';
import { describe, expect, it } from 'vitest';

const WORD_CAP = 32;
const OVER_WORD_CAP = 40;

describe('searchQuery', () => {
  it('collapses runs of spaces and trims the ends', () => {
    expect(committableQuery('  first   light \t ')).toBe('first light');
  });

  it('needs two characters before it asks the server', () => {
    expect(isSearchableQuery('a')).toBe(false);
    expect(isSearchableQuery(' a ')).toBe(false);
    expect(isSearchableQuery('ab')).toBe(true);
  });

  it('keeps at most 32 words, ending at the last allowed word', () => {
    const words = Array.from({ length: OVER_WORD_CAP }, (_, index) => `w${String(index)}`);

    const committed = committableQuery(words.join(' '));

    expect(committed.split(' ')).toHaveLength(WORD_CAP);
    expect(committed.endsWith(`w${String(WORD_CAP - 1)}`)).toBe(true);
  });

  it('cuts a long query to the character cap without splitting a character', () => {
    const committed = committableQuery('é'.repeat(MAX_QUERY_LENGTH + 1));

    expect(Array.from(committed)).toHaveLength(MAX_QUERY_LENGTH);
  });

  it('leaves a short query as it is, tidied', () => {
    expect(committableQuery(' first  light ')).toBe('first light');
  });
});
