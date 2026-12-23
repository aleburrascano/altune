import type { Phase } from '@features/download/core/phase';
import type { Outcome, ReportedStatus } from '@features/download/core/statusReport';
import { confirms, outcomeOf } from '@features/download/core/statusReport';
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

describe('how a download ended, from its status and the event that announced it', () => {
  it.each<[ReportedStatus, Outcome, Outcome | null]>([
    ['ready', 'completed', 'completed'],
    ['ready', 'failed', 'completed'],
    ['failed', 'failed', 'failed'],
    ['failed', 'completed', 'failed'],
    ['unknown', 'completed', 'completed'],
    ['unknown', 'failed', 'failed'],
    ['pending', 'completed', null],
    ['pending', 'failed', null],
    ['missing', 'completed', 'completed'],
    ['missing', 'failed', 'failed'],
  ])('the status %s after the event %s means %s', (status, announced, outcome) => {
    expect(outcomeOf({ status, failureReason: null, facts: null }, announced)).toBe(outcome);
  });
});
