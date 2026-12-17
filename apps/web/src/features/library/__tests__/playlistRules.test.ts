import { isTrackGone } from '@features/library/core/errors';
import {
  addedText,
  checkName,
  createdText,
  MAX_NAME_BYTES,
  movedIds,
  parseTrackNumber,
} from '@features/library/core/playlistRules';
import { ApiError } from '@shared/failure';
import { playlistOf } from '@testing/libraryFakes';
import fc from 'fast-check';
import { describe, expect, it } from 'vitest';

const NOT_FOUND = 404;
const SERVER_ERROR = 500;
const ADDED_THREE = 3;
const BYTES_PER_ACCENTED_LETTER = 2;
const ACCENTED_CHARS_AT_LIMIT = MAX_NAME_BYTES / BYTES_PER_ACCENTED_LETTER;

describe('a playlist name', () => {
  it('trims it and accepts it', () => {
    expect(checkName('  Morning  ', null)).toEqual({ ok: true, name: 'Morning' });
  });

  it('refuses an empty name, a name over the limit, and the name it already has', () => {
    expect(checkName('   ', null)).toMatchObject({
      ok: false,
      problem: 'Give the playlist a name.',
    });
    expect(checkName('x'.repeat(MAX_NAME_BYTES + 1), null)).toMatchObject({ ok: false });
    expect(checkName(' Morning ', 'Morning')).toMatchObject({
      ok: false,
      problem: 'That is already its name.',
    });
  });

  it('accepts an ASCII name of exactly the byte limit', () => {
    expect(checkName('x'.repeat(MAX_NAME_BYTES), null)).toEqual({
      ok: true,
      name: 'x'.repeat(MAX_NAME_BYTES),
    });
  });

  it('refuses a non-ASCII name that is under the character limit but over the byte limit', () => {
    const name = 'é'.repeat(ACCENTED_CHARS_AT_LIMIT + 1);

    expect(name.length).toBeLessThanOrEqual(MAX_NAME_BYTES);
    expect(checkName(name, null)).toEqual({
      ok: false,
      problem:
        'Use a shorter name, up to 100 bytes. Plain letters count as 1; accented, non-Latin and emoji characters count as 2 to 4.',
    });
  });

  it('accepts a non-ASCII name of exactly the byte limit', () => {
    const name = 'é'.repeat(ACCENTED_CHARS_AT_LIMIT);

    expect(checkName(name, null)).toEqual({ ok: true, name });
  });
});

describe('what adding tracks tells the person', () => {
  it('says what was added and what was already there', () => {
    expect(addedText({ added: 1, skipped: 0 }, 'Morning')).toBe('Added to Morning.');
    expect(addedText({ added: ADDED_THREE, skipped: 1 }, 'Morning')).toBe(
      'Added 3 songs to Morning. 1 already there.',
    );
    expect(addedText({ added: 0, skipped: 1 }, 'Morning')).toBe('Already in Morning.');
    expect(addedText({ added: 0, skipped: 2 }, 'Morning')).toBe(
      'All 2 songs were already in Morning.',
    );
  });

  it('says a new playlist was made even when filling it failed', () => {
    const playlist = playlistOf({ name: 'Road trip' });

    expect(createdText({ playlist, outcome: { added: 1, skipped: 0 }, addFailed: false })).toBe(
      'Created Road trip. Added to Road trip.',
    );
    expect(createdText({ playlist, outcome: null, addFailed: true })).toBe(
      'Created Road trip, but the songs could not be added. Add them from the playlist.',
    );
  });
});

describe('a track that is already gone', () => {
  it('counts a missing track and an orphaned one as gone, and a server fault as not', () => {
    expect(isTrackGone(new ApiError(NOT_FOUND, 'no', undefined))).toBe(true);
    expect(isTrackGone(new ApiError(SERVER_ERROR, 'no', 'library.audio_orphaned'))).toBe(true);
    expect(isTrackGone(new ApiError(SERVER_ERROR, 'boom', undefined))).toBe(false);
    expect(isTrackGone(new Error('offline'))).toBe(false);
  });
});

const trackIds = fc.uniqueArray(fc.string(), { minLength: 2 });
const oneStep = fc.constantFrom<-1 | 1>(-1, 1);

describe('moving a track one place in a playlist', () => {
  it('swaps it with its neighbour and leaves every other track in place', () => {
    fc.assert(
      fc.property(trackIds, fc.nat(), oneStep, (ids, pick, step) => {
        const from = pick % ids.length;
        const to = from + step;
        const moved = movedIds(ids, String(ids[from]), step);

        if (to < 0 || to >= ids.length) {
          expect(moved).toBeNull();
          return;
        }
        expect(moved?.[to]).toBe(ids[from]);
        expect(moved?.[from]).toBe(ids[to]);
        expect(moved?.filter((_, index) => index !== from && index !== to)).toEqual(
          ids.filter((_, index) => index !== from && index !== to),
        );
      }),
    );
  });

  it('moves nothing when the track is not in the playlist', () => {
    expect(movedIds(['a', 'b'], 'gone', 1)).toBeNull();
    expect(movedIds(['a', 'b'], 'gone', -1)).toBeNull();
  });
});

const LARGEST_TRACK_NUMBER = 999_999_999;

describe('a typed track number', () => {
  it('reads every whole number from 1 to nine digits, with spaces around it', () => {
    fc.assert(
      fc.property(fc.integer({ min: 1, max: LARGEST_TRACK_NUMBER }), (number) => {
        expect(parseTrackNumber(`  ${number} `)).toBe(number);
      }),
    );
  });

  it.each(['', '0', '-1', '1.5', 'x12', '12x', '1 2', '1234567890'])('refuses %j', (text) => {
    expect(parseTrackNumber(text)).toBeNull();
  });
});
