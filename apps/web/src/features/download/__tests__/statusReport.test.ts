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
  ])('showing %s when the server is at %s: %s', (shown, expected, matches) => {
    expect(confirms(shown, expected)).toBe(matches);
  });
});

const READY: EndReport = { status: 'ready', facts: null };
const FAILED: EndReport = { status: 'failed', reason: 'storage_failed', facts: null };
const COMPLETED_EVENT: EndEvent = { type: 'completed', trackId: 'track-1' };
const FAILED_EVENT: EndEvent = { type: 'failed', trackId: 'track-1', reason: 'no_match_found' };
const UNREAD: EndReport = { status: 'failed', reason: 'no_match_found', facts: null };

describe('how a download ended, from its status and the event that announced it', () => {
  it.each<[TrackStatusReport, EndEvent, EndReport | null]>([
    [READY, COMPLETED_EVENT, READY],
    [READY, FAILED_EVENT, READY],
    [FAILED, FAILED_EVENT, FAILED],
    [FAILED, COMPLETED_EVENT, FAILED],
    [{ status: 'unknown' }, COMPLETED_EVENT, READY],
    [{ status: 'unknown' }, FAILED_EVENT, UNREAD],
    [{ status: 'pending' }, COMPLETED_EVENT, null],
    [{ status: 'pending' }, FAILED_EVENT, null],
    [{ status: 'missing' }, COMPLETED_EVENT, READY],
    [{ status: 'missing' }, FAILED_EVENT, UNREAD],
  ])('the status %o after the event %o means %o', (report, announced, end) => {
    expect(endOf(report, announced)).toEqual(end);
  });
});
