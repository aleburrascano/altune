import {
  eventOf,
  lifecycleEventOf,
  namedCases,
  sharedState,
} from '@features/download/__tests__/sharedCases';
import { errorReasonOf } from '@features/download/core/errorReason';
import type { LifecycleEvent, LifecycleState } from '@features/download/core/lifecycle';
import { EMPTY_LIFECYCLE, nextLifecycle } from '@features/download/core/lifecycle';
import type { Phase } from '@features/download/core/phase';
import type { RetryRefusal } from '@features/download/core/retry';
import type { ShownDownload } from '@features/download/core/shownDownloads';
import {
  cardRows,
  errorText,
  offersRetry,
  shownDownloads,
  shownState,
} from '@features/download/core/shownDownloads';
import { listOf } from '@shared/apiClient';
import { describe, expect, it } from 'vitest';

const CARD_ROWS = 3;

function shownIn(...phases: readonly Phase[]): readonly ShownDownload[] {
  const entries = Object.fromEntries(
    phases.map((phase, index) => {
      const trackId = `${phase}-${String(index)}`;
      return [trackId, { trackId, phase, title: null, artist: null }];
    }),
  );
  return shownDownloads(sharedState({ entries, statuses: {} }));
}

function rowsFor(...phases: readonly Phase[]): string[] {
  return cardRows(shownIn(...phases)).map((row) => row.trackId);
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

  it.each<Phase>(['finding', 'downloading', 'finishing', 'failed', 'retrying'])(
    'leaves finished songs out while another song is %s',
    (phase) => {
      expect(rowsFor('done', phase)).toEqual([`${phase}-1`]);
    },
  );

  it('names up to three songs once every song has finished', () => {
    expect(rowsFor('done')).toEqual(['done-0']);
    expect(rowsFor('done', 'done', 'done')).toEqual(['done-0', 'done-1', 'done-2']);
    expect(rowsFor('done', 'done', 'done', 'done')).toEqual(['done-0', 'done-1', 'done-2']);
  });

  it('holds no row when there is no song', () => {
    expect(rowsFor()).toEqual([]);
  });
});

describe('the notice that updates are interrupted', () => {
  it.each<[string, readonly Phase[], boolean, boolean]>([
    ['shows while a song downloads and the stream is cut off', ['failed', 'finding'], true, true],
    ['does not show while the stream is live', ['finding'], false, false],
    ['does not show when nothing downloads', ['failed', 'done', 'retrying'], true, false],
    ['does not show with no song at all', [], true, false],
  ])('%s', (_what, phases, isCutOff, isInterrupted) => {
    expect(shownState(shownIn(...phases), isCutOff, 0).interrupted).toBe(isInterrupted);
  });
});

describe('whether a failed song offers Retry: the cases shared with the Swift app', () => {
  const REFUSALS = [
    'already-running',
    'not-failed',
    'cooling-down',
    'rate-limited',
    'paused',
    'unavailable',
    'not-found',
    'signed-out',
    'offline',
    'timeout',
    'server',
    'unknown',
  ] as const satisfies readonly RetryRefusal[];
  const cases = namedCases('refusal.json', {
    shapes: [['name', 'refusal', 'events', 'offersRetry']],
  });

  function apply(state: LifecycleState, event: LifecycleEvent): LifecycleState {
    return nextLifecycle(state, event)?.state ?? state;
  }

  it('has a case for every refusal', () => {
    expect(new Set(cases.map(([, test]) => test.refusal))).toEqual(new Set(REFUSALS));
  });

  it.each(cases)('%s', (_name, test) => {
    const trackId = 't1';
    const refusal = REFUSALS.find((known) => known === test.refusal) ?? 'unknown';
    const refused: readonly LifecycleEvent[] = [
      { type: 'failed', trackId, reason: 'unknown', attempt: null },
      { type: 'retrySent', trackId },
      { type: 'retryRefused', trackId, refusal },
    ];
    const later = listOf(test.events, 'events', eventOf).map(lifecycleEventOf);

    const state = [...refused, ...later].reduce(apply, EMPTY_LIFECYCLE);

    expect(shownDownloads(state).map(offersRetry)).toEqual([test.offersRetry]);
  });
});

describe('why a download failed, in words', () => {
  it.each([
    ['no_match_found', "Couldn't find this song. Try another version of it."],
    ['no_confident_match', "Couldn't find this song. Try another version of it."],
    ['source_unavailable', "Couldn't reach the music service. Try again."],
    ['download_failed', 'The download failed. Try again.'],
    ['storage_failed', "Couldn't save this song. Try again."],
    ['acquisition_cancelled', 'The download was cancelled. Try again to get it.'],
    ['acquisition_failed', "Couldn't get this song. Try again."],
    ['acquisition_refused', 'Too busy to get this song. Try again.'],
    ['a_code_from_next_year', "Couldn't get this song. Try again."],
    ['', "Couldn't get this song. Try again."],
  ])('words the reason "%s" as "%s", with or without a detail after it', (code, words) => {
    for (const sent of [code, `${code}: ytdlp: exit 1`]) {
      const reason = errorReasonOf(sent);
      expect(errorText({ kind: 'download', reason, refusal: null })).toBe(words);
    }
  });
});
