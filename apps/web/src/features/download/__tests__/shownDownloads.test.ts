import { sharedState } from '@features/download/__tests__/sharedCases';
import type { Phase } from '@features/download/core/phase';
import { cardRows, shownDownloads } from '@features/download/core/shownDownloads';
import { describe, expect, it } from 'vitest';

const CARD_ROWS = 3;

function rowsFor(...phases: readonly Phase[]): string[] {
  const entries = Object.fromEntries(
    phases.map((phase, index) => {
      const trackId = `${phase}-${String(index)}`;
      return [trackId, { trackId, phase, title: null, artist: null }];
    }),
  );
  return cardRows(shownDownloads(sharedState({ entries, statuses: {} }))).map((row) => row.trackId);
}

describe('the rows of the downloads card', () => {
  it('puts failed songs first, so the three rows never hide one behind a running song', () => {
    expect(rowsFor('finding', 'downloading', 'finishing', 'failed')).toEqual([
      'failed-3',
      'finding-0',
      'downloading-1',
    ]);
  });

  it('counts a song whose retry waits for the server as failed', () => {
    expect(rowsFor('finding', 'retrying')).toEqual(['retrying-1', 'finding-0']);
  });

  it('holds three rows and no more', () => {
    expect(rowsFor('failed', 'failed', 'failed')).toHaveLength(CARD_ROWS);
    expect(rowsFor('failed', 'failed', 'failed', 'failed')).toHaveLength(CARD_ROWS);
  });

  it('leaves finished songs out', () => {
    expect(rowsFor('done', 'finding')).toEqual(['finding-1']);
    expect(rowsFor('done')).toEqual([]);
  });
});
