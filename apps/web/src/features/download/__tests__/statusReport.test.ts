import type { Phase } from '@features/download/core/phase';
import type { EndEvent, EndReport, TrackStatusReport } from '@features/download/core/statusReport';
import { confirms, endOf } from '@features/download/core/statusReport';
import { describe, expect, it } from 'vitest';

describe('what is shown matches the server', () => {
  it.each<[Phase | undefined, Phase, boolean]>([
    ['finishing', 'finishing', true],
    ['done', 'finishing', true],
    ['downloading', 'finishing', false],
    ['failed', 'finishing', false],
    ['failed', 'failed', true],
    ['done', 'failed', false],
    [undefined, 'finishing', false],
  ])('showing %s while the server is at %s counts as %s', (shown, expected, matches) => {
    expect(confirms(shown, expected)).toBe(matches);
  });
});

const READY: EndReport = { status: 'ready', facts: null };
const FAILED: EndReport = { status: 'failed', reason: 'storage_failed', facts: null };
const COMPLETED_EVENT: EndEvent = { type: 'completed', trackId: 'track-1' };
const FAILED_EVENT: EndEvent = { type: 'failed', trackId: 'track-1', reason: 'no_match_found' };
const UNREAD: EndReport = { status: 'failed', reason: 'no_match_found', facts: null };

describe('how a download ended, from its status and the event that announced it', () => {
  it.each<[string, TrackStatusReport, EndReport, EndReport]>([
    ['the server says ready', READY, READY, READY],
    ['the server says failed', FAILED, FAILED, FAILED],
    ['this app does not know the status', { status: 'unknown' }, READY, UNREAD],
    ['the server no longer knows the song', { status: 'missing' }, READY, UNREAD],
  ])('when %s', (_when, report, afterCompleted, afterFailed) => {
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
