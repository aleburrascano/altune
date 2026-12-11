import type { FailureKind } from '@shared/failure';
import { failureReason } from '@shared/ui/core/failureReason';
import { describe, expect, it } from 'vitest';

const REASONS: readonly (readonly [FailureKind, string])[] = [
  ['offline', 'You seem to be offline.'],
  ['timeout', 'The server took too long to answer.'],
  ['unauthorized', 'Your session has ended. Sign in again.'],
  ['not-found', 'It could not be found.'],
  ['rate-limited', 'Too many requests. Wait a moment.'],
  ['conflict', 'That is not allowed right now.'],
  ['limit-reached', 'That is not allowed right now.'],
  ['server', 'The server had a problem.'],
  ['rejected', 'Something went wrong.'],
  ['unknown', 'Something went wrong.'],
];

describe('failureReason', () => {
  it.each(REASONS)('words %s as a reason', (kind, text) => {
    expect(failureReason(kind)).toBe(text);
  });
});
