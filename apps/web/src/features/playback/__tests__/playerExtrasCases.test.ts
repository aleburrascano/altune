import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { fieldsOf, flagOf, listOf, numberOf, numberOrNull, textOf } from '@shared/apiClient';
import { activeLineIndex, lyricsView } from '@features/playback/core/lyrics';
import { PLAYBACK_RATES } from '@features/playback/core/rate';
import { SLEEP_MINUTES, minutesLeft, nextCheckMs } from '@features/playback/core/sleepTimer';
import { toVolume, volumeLabel } from '@features/playback/core/volume';

const CASES_DIRECTORY = `${resolve(process.cwd(), '../../packages/test-cases/playback/extras')}/`;
const NOW = 1_000_000;
const BELOW = -3;
const ABOVE = 4;
const HALF = 0.5;
const ALMOST_THREE_QUARTERS = 0.255;

function load(file: string): Readonly<Record<string, unknown>> {
  const parsed: unknown = JSON.parse(readFileSync(`${CASES_DIRECTORY}${file}`, 'utf8'));
  return fieldsOf(parsed, file);
}

function numbers(value: unknown, at: string): number[] {
  return listOf(value, at, numberOf);
}

function rows(file: string, key: string): readonly Readonly<Record<string, unknown>>[] {
  return listOf(load(file)[key], `${file}.${key}`, fieldsOf);
}

describe('the shared lyrics cases', () => {
  it.each(rows('lyrics.json', 'activeLine').map((row) => [textOf(row['name'], 'name'), row]))(
    'active line: %s',
    (_name, row) => {
      const lines = numbers(row['lines'], 'lines').map((milliseconds) => ({
        line: 'la',
        milliseconds,
      }));
      const position = numberOrNull(row['positionMs'], 'positionMs') ?? Number.NaN;

      expect(activeLineIndex(lines, position)).toBe(numberOf(row['expect'], 'expect'));
    },
  );

  it.each(rows('lyrics.json', 'view').map((row) => [textOf(row['name'], 'name'), row]))(
    'view: %s',
    (_name, row) => {
      const synced = Array.from({ length: numberOf(row['synced'], 'synced') }, () => ({
        line: 'la',
        milliseconds: 0,
      }));
      const lyrics = {
        plain: textOf(row['plain'], 'plain'),
        syncedLines: synced,
        writers: [],
        copyright: '',
      };

      const view = lyricsView({
        loading: flagOf(row['loading'], 'loading'),
        failed: flagOf(row['failed'], 'failed'),
        lyrics,
      });

      expect(view).toBe(textOf(row['expect'], 'expect'));
    },
  );
});

describe('the shared player option cases', () => {
  it('offers the same speeds and sleep lengths as every client', () => {
    const options = fieldsOf(load('sleep-timer.json')['options'], 'options');

    expect(PLAYBACK_RATES).toEqual(numbers(options['rates'], 'rates'));
    expect(SLEEP_MINUTES).toEqual(numbers(options['sleepMinutes'], 'sleepMinutes'));
  });

  it.each(rows('sleep-timer.json', 'minutesLeft').map((row) => [textOf(row['name'], 'name'), row]))(
    'minutes left: %s',
    (_name, row) => {
      const remaining = numberOf(row['remainingMs'], 'remainingMs');

      expect(minutesLeft(NOW + remaining, NOW)).toBe(numberOf(row['expect'], 'expect'));
    },
  );

  it.each(rows('sleep-timer.json', 'nextCheckMs').map((row) => [textOf(row['name'], 'name'), row]))(
    'next check: %s',
    (_name, row) => {
      const remaining = numberOf(row['remainingMs'], 'remainingMs');

      expect(nextCheckMs(NOW + remaining, NOW)).toBe(numberOf(row['expect'], 'expect'));
    },
  );
});

describe('volume', () => {
  it('keeps a volume between silent and full, and reads a bad value as silent', () => {
    expect([toVolume(BELOW), toVolume(HALF), toVolume(ABOVE), toVolume(Number.NaN)]).toEqual([
      0,
      HALF,
      1,
      0,
    ]);
  });

  it('says the volume as a percentage', () => {
    expect(volumeLabel(ALMOST_THREE_QUARTERS)).toBe('26%');
  });
});
