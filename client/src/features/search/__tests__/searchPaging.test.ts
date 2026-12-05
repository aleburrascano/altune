import {
  MAX_SEARCH_OFFSET,
  clampQueryWords,
  isSearchableQuery,
  normalizeQuery,
  sliceCodePoints,
} from '@features/search/core/searchPaging';

const MIN_QUERY_LENGTH = 2;

describe('isSearchableQuery', () => {
  it('rejects text whose trimmed length is below the minimum', () => {
    expect(isSearchableQuery('a'.repeat(MIN_QUERY_LENGTH - 1))).toBe(false);
    expect(isSearchableQuery(` ${'a'.repeat(MIN_QUERY_LENGTH - 1)} `)).toBe(false);
  });

  it('accepts text whose trimmed length reaches the minimum', () => {
    expect(isSearchableQuery('a'.repeat(MIN_QUERY_LENGTH))).toBe(true);
    expect(isSearchableQuery(`  ${'a'.repeat(MIN_QUERY_LENGTH)}  `)).toBe(true);
  });
});

const SERVER_WORD_CAP = 32;

const SERVER_OFFSET_CAP = 200;
const SLICE_WIDTH = 3;
const WIDE_SLICE = 10;
const NARROW_SLICE = 5;

function wordsOf(count: number): string {
  return Array.from({ length: count }, () => 'w').join(' ');
}

function numberedWords(count: number): string[] {
  return Array.from({ length: count }, (_, index) => `w${index}`);
}

function joinWithMixedWhitespace(words: string[]): string {
  const separators = [' \t\n ', ' ', '　 ', '  '];
  return words.reduce(
    (text, word, index) => `${text}${separators[index % separators.length]}${word}`,
  );
}

describe('clampQueryWords', () => {
  it('leaves a query under the word cap unchanged', () => {
    expect(clampQueryWords(wordsOf(SERVER_WORD_CAP - 1))).toBe(wordsOf(SERVER_WORD_CAP - 1));
  });

  it('leaves a query at the word cap unchanged, trailing space included', () => {
    expect(clampQueryWords(wordsOf(SERVER_WORD_CAP))).toBe(wordsOf(SERVER_WORD_CAP));
    expect(clampQueryWords(`${wordsOf(SERVER_WORD_CAP)}  `)).toBe(`${wordsOf(SERVER_WORD_CAP)}  `);
  });

  it('cuts a query over the word cap after its last allowed word', () => {
    expect(clampQueryWords(wordsOf(SERVER_WORD_CAP + 1))).toBe(wordsOf(SERVER_WORD_CAP));
  });

  it('counts runs of mixed whitespace as one separator', () => {
    const spaced = joinWithMixedWhitespace(numberedWords(SERVER_WORD_CAP + 1));
    const expected = joinWithMixedWhitespace(numberedWords(SERVER_WORD_CAP));
    expect(clampQueryWords(spaced)).toBe(expected);
  });
});

describe('MAX_SEARCH_OFFSET', () => {
  it('matches the server MaxSearchOffset', () => {
    expect(MAX_SEARCH_OFFSET).toBe(SERVER_OFFSET_CAP);
  });
});

describe('sliceCodePoints', () => {
  it('cuts BMP-only text at max characters', () => {
    expect(sliceCodePoints('abcdef', SLICE_WIDTH)).toBe('abc');
  });

  it('keeps an astral character whole when it ends exactly at the boundary', () => {
    expect(sliceCodePoints('ab😀cd', SLICE_WIDTH)).toBe('ab😀');
  });

  it('drops an astral character that would straddle the boundary', () => {
    expect(sliceCodePoints('ab😀😀', SLICE_WIDTH)).toBe('ab😀');
    expect(sliceCodePoints('😀😀', 1)).toBe('😀');
  });

  it('returns text shorter than max unchanged', () => {
    expect(sliceCodePoints('a😀', WIDE_SLICE)).toBe('a😀');
  });

  it('returns an empty string for empty text', () => {
    expect(sliceCodePoints('', NARROW_SLICE)).toBe('');
  });
});

describe('normalizeQuery', () => {
  it('trims leading and trailing whitespace', () => {
    expect(normalizeQuery('  radiohead  ')).toBe('radiohead');
  });

  it('collapses a run of inner spaces to one space', () => {
    expect(normalizeQuery('A  b')).toBe('A b');
    expect(normalizeQuery('the    national')).toBe('the national');
  });

  it('collapses tabs and newlines between words to one space', () => {
    expect(normalizeQuery('a\t\tb\nc')).toBe('a b c');
  });

  it('keeps the case as typed', () => {
    expect(normalizeQuery('Radio Head')).toBe('Radio Head');
  });

  it('returns an empty string for empty or all-whitespace text', () => {
    expect(normalizeQuery('')).toBe('');
    expect(normalizeQuery(' \t\n ')).toBe('');
  });
});
