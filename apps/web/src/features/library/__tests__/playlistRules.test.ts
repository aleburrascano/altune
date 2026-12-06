import { describe, expect, it } from 'vitest';
import { ApiError } from '@shared/failure';
import { isTrackGone } from '@features/library/core/errors';
import {
  MAX_NAME_LENGTH,
  addedText,
  checkName,
  createdText,
} from '@features/library/core/playlistRules';
import { playlistOf } from '@testing/libraryFakes';

const NOT_FOUND = 404;
const SERVER_ERROR = 500;
const ADDED_THREE = 3;

describe('a playlist name', () => {
  it('trims it and accepts it', () => {
    expect(checkName('  Morning  ', null)).toEqual({ ok: true, name: 'Morning' });
  });

  it('refuses an empty name, a name over the limit, and the name it already has', () => {
    expect(checkName('   ', null)).toMatchObject({
      ok: false,
      problem: 'Give the playlist a name.',
    });
    expect(checkName('x'.repeat(MAX_NAME_LENGTH + 1), null)).toMatchObject({ ok: false });
    expect(checkName('x'.repeat(MAX_NAME_LENGTH), null)).toMatchObject({ ok: true });
    expect(checkName(' Morning ', 'Morning')).toMatchObject({
      ok: false,
      problem: 'That is already its name.',
    });
  });
});

describe('what adding tracks tells the person', () => {
  it('says what was added and what was already there', () => {
    expect(addedText({ added: 1, skipped: 0 }, 'Morning')).toBe('Added to Morning.');
    expect(addedText({ added: ADDED_THREE, skipped: 1 }, 'Morning')).toBe(
      'Added 3 tracks to Morning. 1 already there.',
    );
    expect(addedText({ added: 0, skipped: 1 }, 'Morning')).toBe('Already in Morning.');
    expect(addedText({ added: 0, skipped: 2 }, 'Morning')).toBe(
      'All 2 tracks were already in Morning.',
    );
  });

  it('says a new playlist was made even when filling it failed', () => {
    const playlist = playlistOf({ name: 'Road trip' });

    expect(createdText({ playlist, outcome: { added: 1, skipped: 0 }, addFailed: false })).toBe(
      'Created Road trip. Added to Road trip.',
    );
    expect(createdText({ playlist, outcome: null, addFailed: true })).toBe(
      'Created Road trip, but the tracks could not be added. Add them from the playlist.',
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
