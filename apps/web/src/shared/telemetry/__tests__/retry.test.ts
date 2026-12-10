import { describe, expect, it } from 'vitest';
import { ApiError, HTTP_SERVER_ERROR_STATUS, NetworkFailure } from '@shared/failure';
import { backoffMs, failureOf, flushAllowed, outcomeOfFailure } from '@shared/telemetry/core/retry';
import type { SendFailure } from '@shared/telemetry/core/retry';
import {
  fieldsAt,
  flagAt,
  namedCases,
  numberAt,
  textAt,
} from '@shared/telemetry/__tests__/sharedCases';
import type { Fields } from '@shared/telemetry/__tests__/sharedCases';

function failureOfRow(row: Fields): SendFailure {
  const error = fieldsAt(row, 'error');
  const kind = textAt(error, 'kind');
  if (kind === 'api') return { kind, status: numberAt(error, 'status') };
  if (kind === 'network') return { kind };
  return { kind: 'other' };
}

describe('backoffMs: the cases shared with the Swift app', () => {
  it.each(namedCases('retry.json', 'backoff'))('%s', (_name, row) => {
    expect(backoffMs(numberAt(row, 'failedPasses'), numberAt(row, 'random'))).toBe(
      numberAt(row, 'expectMs'),
    );
  });
});

describe('outcomeOfFailure: the cases shared with the Swift app', () => {
  it.each(namedCases('retry.json', 'outcome'))('%s', (_name, row) => {
    expect(outcomeOfFailure(failureOfRow(row))).toBe(textAt(row, 'expect'));
  });
});

describe('flushAllowed: the cases shared with the Swift app', () => {
  it.each(namedCases('retry.json', 'gate'))('%s', (_name, row) => {
    expect(flushAllowed(numberAt(row, 'retryAtMs'), numberAt(row, 'nowMs'))).toBe(
      flagAt(row, 'expectFlushNow'),
    );
  });
});

describe('failureOf', () => {
  it('reads the status of a refusal, a lost connection and anything else', () => {
    expect(failureOf(new ApiError(HTTP_SERVER_ERROR_STATUS, 'down', undefined))).toEqual({
      kind: 'api',
      status: HTTP_SERVER_ERROR_STATUS,
    });
    expect(failureOf(new NetworkFailure('unreachable', 'offline'))).toEqual({ kind: 'network' });
    expect(failureOf(new Error('odd'))).toEqual({ kind: 'other' });
  });
});
