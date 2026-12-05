import type { SyncedLine } from '@shared/apiClient';
import { partialOf } from '@testing/typedDoubles';

import { activeLineIndex, _lyricsView } from '@features/playback/core/lyricsSync';

function line(milliseconds: number): SyncedLine {
  return { timecode: '00:00', line: `line@${String(milliseconds)}`, milliseconds, duration: 500 };
}

const SECOND_MS = 1000;
const SECOND_LINE_MS = SECOND_MS;
const THIRD_LINE_MS = 2000;
const JUST_BEFORE_THIRD_LINE_MS = 1999;
const PAST_LAST_LINE_MS = 5000;
const HALF_SECOND_MS = 500;
const ONE_AND_HALF_SECONDS_MS = 1500;
const TWO_AND_HALF_SECONDS_MS = 2500;
const SECOND_INDEX = 1;
const THIRD_INDEX = 2;

describe('activeLineIndex — which synced line is current at a position', () => {
  const lines = [line(0), line(SECOND_LINE_MS), line(THIRD_LINE_MS)];

  it('is -1 before the first line begins', () => {
    expect(activeLineIndex(lines, -1)).toBe(-1);
  });

  it('activates a line exactly at its timestamp', () => {
    expect(activeLineIndex(lines, SECOND_LINE_MS)).toBe(SECOND_INDEX);
  });

  it('holds the previous line until the next one begins', () => {
    expect(activeLineIndex(lines, JUST_BEFORE_THIRD_LINE_MS)).toBe(SECOND_INDEX);
  });

  it('activates the last line once its timestamp has passed', () => {
    expect(activeLineIndex(lines, PAST_LAST_LINE_MS)).toBe(THIRD_INDEX);
  });

  it('is -1 for an empty lyric', () => {
    expect(activeLineIndex([], PAST_LAST_LINE_MS)).toBe(-1);
  });

  it('is -1 when the playback position is NaN, not the last line', () => {
    expect(activeLineIndex(lines, Number.NaN)).toBe(-1);
  });

  it('skips a line whose milliseconds is null instead of treating it as 0', () => {
    const bad = partialOf<SyncedLine>({ ...line(0), milliseconds: null });
    expect(activeLineIndex([bad, line(SECOND_LINE_MS)], HALF_SECOND_MS)).toBe(-1);
    expect(activeLineIndex([bad, line(SECOND_LINE_MS)], ONE_AND_HALF_SECONDS_MS)).toBe(
      SECOND_INDEX,
    );
  });

  it('skips a line whose milliseconds is a non-numeric string', () => {
    const bad = partialOf<SyncedLine>({ ...line(0), milliseconds: 'abc' });
    expect(activeLineIndex([line(0), bad, line(THIRD_LINE_MS)], SECOND_MS)).toBe(0);
    expect(activeLineIndex([line(0), bad, line(THIRD_LINE_MS)], TWO_AND_HALF_SECONDS_MS)).toBe(
      THIRD_INDEX,
    );
  });
});

describe('_lyricsView — which view the lyrics sheet shows', () => {
  it('is loading first, ahead of an error and content', () => {
    expect(_lyricsView({ isLoading: true, isError: true, plain: 'words', syncedCount: 3 })).toBe(
      'loading',
    );
  });

  it('is error ahead of any content when not loading', () => {
    expect(_lyricsView({ isLoading: false, isError: true, plain: 'words', syncedCount: 3 })).toBe(
      'error',
    );
  });

  it('is synced when synced lines exist and it is neither loading nor errored', () => {
    expect(_lyricsView({ isLoading: false, isError: false, plain: 'words', syncedCount: 1 })).toBe(
      'synced',
    );
  });

  it('is plain when there are no synced lines but non-blank plain text', () => {
    expect(_lyricsView({ isLoading: false, isError: false, plain: 'words', syncedCount: 0 })).toBe(
      'plain',
    );
  });

  it('is unavailable when the plain text is only whitespace', () => {
    expect(_lyricsView({ isLoading: false, isError: false, plain: '   ', syncedCount: 0 })).toBe(
      'unavailable',
    );
  });

  it('is unavailable when there is nothing at all', () => {
    expect(_lyricsView({ isLoading: false, isError: false, plain: '', syncedCount: 0 })).toBe(
      'unavailable',
    );
  });
});
