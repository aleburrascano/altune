import {
  committableQuery,
  isSearchableQuery,
  MAX_QUERY_LENGTH,
} from '@features/search/core/searchQuery';
import fc from 'fast-check';
import { describe, expect, it } from 'vitest';

const WORD_CAP = 32;
const OVER_WORD_CAP = 40;

function wordsOf(count: number): string {
  return Array.from({ length: count }, (_, index) => `w${String(index)}`).join(' ');
}

function codePoints(text: string): number {
  return Array.from(text).length;
}

const SPACE_RUN_OR_EDGE_PATTERN = /\s\s|^\s|\s$/u;

const spacing = fc.constantFrom(' ', '  ', '\t', '\n', ' \u00a0 ');
const word = fc.string({ unit: 'binary', minLength: 1, maxLength: 12 });
const rawQuery = fc.oneof(
  fc.string({ unit: 'binary', maxLength: 400 }),
  fc
    .array(fc.tuple(word, spacing), { maxLength: 60 })
    .map((parts) => parts.map(([text, gap]) => `${text}${gap}`).join('')),
);

describe('the query sent to the server', () => {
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

  it('keeps a query of exactly 32 words whole', () => {
    expect(committableQuery(wordsOf(WORD_CAP))).toBe(wordsOf(WORD_CAP));
  });

  it('drops the 33rd word', () => {
    expect(committableQuery(wordsOf(WORD_CAP + 1))).toBe(wordsOf(WORD_CAP));
  });

  it('keeps a query of exactly 200 code points whole', () => {
    const atCap = 'é'.repeat(MAX_QUERY_LENGTH);

    expect(committableQuery(atCap)).toBe(atCap);
  });

  it('counts a character outside the basic plane as one code point', () => {
    const atCap = '\u{1F3B5}'.repeat(MAX_QUERY_LENGTH);

    expect(committableQuery(`${atCap}x`)).toBe(atCap);
  });
});

describe('a committed query, for any text typed', () => {
  it('has at most 32 words', () => {
    fc.assert(
      fc.property(rawQuery, (raw) => {
        const committed = committableQuery(raw);

        expect(committed === '' ? 0 : committed.split(' ').length).toBeLessThanOrEqual(WORD_CAP);
      }),
    );
  });

  it('has at most 200 code points', () => {
    fc.assert(
      fc.property(rawQuery, (raw) => {
        expect(codePoints(committableQuery(raw))).toBeLessThanOrEqual(MAX_QUERY_LENGTH);
      }),
    );
  });

  it('has no run of spaces and no space at either end', () => {
    fc.assert(
      fc.property(rawQuery, (raw) => {
        const committed = committableQuery(raw);

        expect(committed).not.toMatch(SPACE_RUN_OR_EDGE_PATTERN);
      }),
    );
  });

  it('commits to itself a second time', () => {
    fc.assert(
      fc.property(rawQuery, (raw) => {
        const committed = committableQuery(raw);

        expect(committableQuery(committed)).toBe(committed);
      }),
    );
  });
});
