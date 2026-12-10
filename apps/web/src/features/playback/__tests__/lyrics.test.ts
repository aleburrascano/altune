import { describe, expect, it } from 'vitest';
import { flagOf, numberOf, numberOrNull, textOf } from '@shared/apiClient';
import { activeLineIndex, lyricsView } from '@features/playback/core/lyrics';
import { namedRows, numbers } from '@features/playback/__tests__/sharedCases';

describe('the shared lyrics cases', () => {
  it.each(namedRows('lyrics.json', 'activeLine'))('active line: %s', (_name, row) => {
    const lines = numbers(row['lines'], 'lines').map((milliseconds) => ({
      line: 'la',
      milliseconds,
    }));
    const position = numberOrNull(row['positionMs'], 'positionMs') ?? Number.NaN;

    expect(activeLineIndex(lines, position)).toBe(numberOf(row['expect'], 'expect'));
  });

  it.each(namedRows('lyrics.json', 'view'))('view: %s', (_name, row) => {
    const syncedLines = Array.from({ length: numberOf(row['synced'], 'synced') }, () => ({
      line: 'la',
      milliseconds: 0,
    }));
    const lyrics = {
      plain: textOf(row['plain'], 'plain'),
      syncedLines,
      writers: [],
      copyright: '',
    };

    const view = lyricsView({
      loading: flagOf(row['loading'], 'loading'),
      failed: flagOf(row['failed'], 'failed'),
      lyrics,
    });

    expect(view).toBe(textOf(row['expect'], 'expect'));
  });
});
