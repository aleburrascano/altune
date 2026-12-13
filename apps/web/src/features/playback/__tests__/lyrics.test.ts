import { namedRows, numbers } from '@features/playback/__tests__/sharedCases';
import { activeLineIndex, lyricsView } from '@features/playback/core/lyrics';
import { flagOf, numberOf, numberOrNull, textOf } from '@shared/apiClient';
import { describe, expect, it } from 'vitest';

describe('the shared lyrics cases', () => {
  it.each(namedRows('lyrics.json', 'activeLine'))('active line: %s', (_name, row) => {
    const lines = numbers(row.lines, 'lines').map((milliseconds) => ({
      line: 'la',
      milliseconds,
      durationMs: 0,
    }));
    const position = numberOrNull(row.positionMs, 'positionMs') ?? Number.NaN;

    expect(activeLineIndex(lines, position)).toBe(numberOf(row.expect, 'expect'));
  });

  it.each(namedRows('lyrics.json', 'view'))('view: %s', (_name, row) => {
    const syncedLines = Array.from({ length: numberOf(row.synced, 'synced') }, () => ({
      line: 'la',
      milliseconds: 0,
      durationMs: 0,
    }));
    const lyrics = {
      plain: textOf(row.plain, 'plain'),
      syncedLines,
      writers: [],
      copyright: '',
      degraded: false,
    };

    const view = lyricsView({
      loading: flagOf(row.loading, 'loading'),
      failed: flagOf(row.failed, 'failed'),
      lyrics,
    });

    expect(view).toBe(textOf(row.expect, 'expect'));
  });
});

const FIRST_START = 1000;
const SECOND_START = 5000;
const THIRD_START = 9000;
const DURATION = 2000;
const LONG_AFTER = 600000;
const NOT_ACTIVE = -1;

describe('a synced line with a duration', () => {
  const lines = [
    { line: 'one', milliseconds: FIRST_START, durationMs: DURATION },
    { line: 'two', milliseconds: SECOND_START, durationMs: DURATION },
    { line: 'three', milliseconds: THIRD_START, durationMs: 0 },
  ];

  it.each([
    ['inside the first line', FIRST_START + 1, 0],
    ['at the end of the first line', FIRST_START + DURATION, NOT_ACTIVE],
    ['in the gap before the next line', SECOND_START - 1, NOT_ACTIVE],
    ['inside the second line', SECOND_START + 1, 1],
  ])('is the active line for its length only: %s', (_name, position, expected) => {
    expect(activeLineIndex(lines, position)).toBe(expected);
  });

  it.each([
    ['as it starts', THIRD_START],
    ['long after it started', LONG_AFTER],
  ])('stays active until the next line when the server sent no duration: %s', (_name, position) => {
    expect(activeLineIndex(lines, position)).toBe(lines.length - 1);
  });
});
