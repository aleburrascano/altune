import { choice, namedCases, PHASES } from '@features/download/__tests__/sharedCases';
import type { EndEvent, EndReport, TrackStatusReport } from '@features/download/core/statusReport';
import { confirms, endOf } from '@features/download/core/statusReport';
import { describe, expect, it } from 'vitest';

describe('whether what is shown matches the server: the cases shared with the Swift app', () => {
  const shapes = [['name', 'shown', 'expected', 'matches']];

  it.each(namedCases('status-shown.json', { shapes }))('%s', (_name, test) => {
    const shown = test.shown === null ? undefined : choice(test.shown, PHASES, 'shown');

    expect(confirms(shown, choice(test.expected, PHASES, 'expected'))).toBe(test.matches);
  });
});

const READY: EndReport = { status: 'ready', facts: null };
const FAILED: EndReport = { status: 'failed', reason: 'storage_failed', facts: null };
const COMPLETED_EVENT: EndEvent = { type: 'completed', trackId: 'track-1' };
const FAILED_EVENT: EndEvent = { type: 'failed', trackId: 'track-1', reason: 'no_match_found' };
const UNREAD: EndReport = { status: 'failed', reason: 'no_match_found', facts: null };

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
    'is not known yet when the song is pending after a $type event',
    (announced) => {
      expect(endOf({ status: 'pending' }, announced)).toBeNull();
    },
  );
});
