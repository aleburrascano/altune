import type { LifecycleEvent, LifecycleState } from '@features/download/core/lifecycle';
import { EMPTY_LIFECYCLE, nextLifecycle } from '@features/download/core/lifecycle';
import type { Phase } from '@features/download/core/phase';
import type { EndEvent, EndReport, TrackStatusReport } from '@features/download/core/statusReport';
import { checkedEvent, confirms, endOf } from '@features/download/core/statusReport';
import { describe, expect, it } from 'vitest';

describe('whether what is shown matches the server', () => {
  it.each<[Phase | 'no row', Phase, 'a match' | 'no match']>([
    ['finishing', 'finishing', 'a match'],
    ['done', 'finishing', 'a match'],
    ['downloading', 'finishing', 'no match'],
    ['failed', 'finishing', 'no match'],
    ['failed', 'failed', 'a match'],
    ['done', 'failed', 'no match'],
    ['no row', 'finishing', 'no match'],
  ])('showing %s while the server is at %s counts as %s', (shown, expected, verdict) => {
    const phase = shown === 'no row' ? undefined : shown;

    expect(confirms(phase, expected)).toBe(verdict === 'a match');
  });
});

const READY: EndReport = { status: 'ready', attempt: null, facts: null };
const FAILED: EndReport = {
  status: 'failed',
  reason: 'storage_failed',
  attempt: null,
  facts: null,
};
const COMPLETED_EVENT: EndEvent = { type: 'completed', trackId: 'track-1', attempt: null };
const FAILED_EVENT: EndEvent = {
  type: 'failed',
  trackId: 'track-1',
  reason: 'no_match_found',
  attempt: null,
};
const UNREAD: EndReport = {
  status: 'failed',
  reason: 'no_match_found',
  attempt: null,
  facts: null,
};

describe('how a download ended, from its status and the event that announced it', () => {
  it.each<[string, TrackStatusReport, EndReport, EndReport]>([
    ['is ready when the server says ready, whatever was announced', READY, READY, READY],
    ['is failed for the reason the server gives, whatever was announced', FAILED, FAILED, FAILED],
    [
      'is what was announced when this app does not know the status',
      { status: 'unknown' },
      READY,
      UNREAD,
    ],
    [
      'is what was announced when the server no longer knows the song',
      { status: 'missing' },
      READY,
      UNREAD,
    ],
  ])('%s', (_what, report, afterCompleted, afterFailed) => {
    expect(endOf(report, COMPLETED_EVENT)).toEqual(afterCompleted);
    expect(endOf(report, FAILED_EVENT)).toEqual(afterFailed);
  });

  it.each([COMPLETED_EVENT, FAILED_EVENT])(
    'is not known yet when the song is pending or being replaced after a $type event',
    (announced) => {
      expect(endOf({ status: 'pending' }, announced)).toBeNull();
      expect(endOf({ status: 'replacing' }, announced)).toBeNull();
    },
  );
});

describe('the attempt that a status answer names', () => {
  const trackId = 'track-1';
  const names = { title: 'First Light', artist: 'Ada Artist' };
  const START_1: LifecycleEvent = { type: 'started', trackId, names, attempt: 1 };
  const LATE_FAILURE_2: LifecycleEvent = { ...FAILED_EVENT, attempt: 2 };
  const LATE_START_2: LifecycleEvent = { ...START_1, attempt: 2 };

  function after(state: LifecycleState, event: LifecycleEvent | null): LifecycleState {
    return event === null ? state : (nextLifecycle(state, event)?.state ?? state);
  }

  it.each<[EndReport, LifecycleEvent, Phase | 'completed']>([
    [READY, LATE_FAILURE_2, 'completed'],
    [FAILED, LATE_START_2, 'failed'],
  ])('keeps late news of an older attempt away: %j', (report, late, phase) => {
    const answer = checkedEvent(trackId, { ...report, attempt: 3 });

    const state = [START_1, answer, late].reduce(after, EMPTY_LIFECYCLE);

    expect(state.get(trackId)).toMatchObject({ phase, attempt: 3 });
  });
});
