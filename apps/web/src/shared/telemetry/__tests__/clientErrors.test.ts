import { describe, expect, it } from 'vitest';
import {
  DEDUPE_WINDOW_MS,
  MAX_TRACKED_ERRORS,
  clientErrorPayload,
  factsOf,
  isReported,
  kindOfError,
} from '@shared/telemetry/core/clientErrors';
import type { ClientErrorSource, ErrorKind } from '@shared/telemetry/core/clientErrors';
import { ApiError, HTTP_UNAUTHORIZED } from '@shared/failure';
import { fieldsOf } from '@shared/apiClient';
import { createClientErrorReporter } from '@shared/telemetry/shell/clientErrors';
import type { ClientEvent } from '@shared/telemetry/core/events';
import { manualTime } from '@testing/manualTime';
import {
  fieldsAt,
  flagAt,
  listAt,
  load,
  namedCases,
  numberAt,
  resolveRepeats,
  resolvedAt,
  textAt,
  textOrNullAt,
} from '@shared/telemetry/__tests__/sharedCases';
import type { Fields } from '@shared/telemetry/__tests__/sharedCases';

const SOURCES: readonly ClientErrorSource[] = [
  'uncaught',
  'unhandled_rejection',
  'boundary',
  'query',
  'mutation',
  'playback',
];
const KINDS: readonly ErrorKind[] = ['failure', 'cancelled', 'session_ended'];

function sourceOf(text: string): ClientErrorSource {
  const found = SOURCES.find((source) => source === text);
  if (found === undefined) throw new Error(`unknown source ${text}`);
  return found;
}

function kindOf(text: string): ErrorKind {
  const found = KINDS.find((kind) => kind === text);
  if (found === undefined) throw new Error(`unknown kind ${text}`);
  return found;
}

describe('the client error limits: the cases shared with the Swift app', () => {
  it('match the constants', () => {
    const limits = fieldsAt(load('client-errors.json'), 'limits');
    expect(DEDUPE_WINDOW_MS).toBe(numberAt(limits, 'dedupeWindowMs'));
    expect(MAX_TRACKED_ERRORS).toBe(numberAt(limits, 'maxTracked'));
  });
});

describe('which errors are reported: the cases shared with the Swift app', () => {
  it.each(namedCases('client-errors.json', 'reported'))('%s', (_name, row) => {
    expect(isReported(sourceOf(textAt(row, 'source')), kindOf(textAt(row, 'kind')))).toBe(
      flagAt(row, 'expect'),
    );
  });

  it('reads a cancelled call, an ended session and a plain failure from a real error', () => {
    const cancelled = new Error('aborted');
    cancelled.name = 'AbortError';
    expect(kindOfError(cancelled)).toBe('cancelled');
    expect(kindOfError(new ApiError(HTTP_UNAUTHORIZED, 'no session', undefined))).toBe(
      'session_ended',
    );
    expect(kindOfError(new Error('boom'))).toBe('failure');
    expect(kindOfError('text')).toBe('failure');
  });
});

describe('the client_error payload: the cases shared with the Swift app', () => {
  it.each(namedCases('client-errors.json', 'payload'))('%s', (_name, row) => {
    const error = fieldsAt(row, 'error');
    const payload = clientErrorPayload(
      sourceOf(textAt(row, 'source')),
      {
        message: resolvedAt(error, 'message'),
        stack: error['stack'] === undefined ? undefined : resolvedAt(error, 'stack'),
        correlationId:
          error['correlationId'] === undefined ? undefined : textAt(error, 'correlationId'),
      },
      textAt(row, 'appVersion'),
    );
    expect(payload).toEqual(resolveRepeats(row['expect']));
  });
});

describe('the correlation id of an error: the cases shared with the Swift app', () => {
  it.each(namedCases('client-errors.json', 'facts'))('%s', (_name, row) => {
    const spec = fieldsAt(row, 'error');
    const message = textAt(spec, 'message');
    const error =
      textAt(spec, 'kind') === 'api'
        ? new ApiError(
            numberAt(spec, 'status'),
            message,
            undefined,
            spec['correlationId'] === undefined ? undefined : textAt(spec, 'correlationId'),
          )
        : new Error(message);
    expect(factsOf(error).correlationId ?? null).toBe(textOrNullAt(row, 'expectCorrelationId'));
  });
});

function errorOf(step: Fields): Error {
  const error = new Error(resolvedAt(step, 'message'));
  if (step['stack'] === undefined) delete error.stack;
  else error.stack = resolvedAt(step, 'stack');
  return error;
}

interface Queued {
  readonly atMs: number;
  readonly event: ClientEvent;
}

describe('the dedupe of repeated errors: the cases shared with the Swift app', () => {
  it.each(namedCases('client-errors.json', 'dedupe'))('%s', async (_name, row) => {
    const time = manualTime();
    const queued: Queued[] = [];
    const reporter = createClientErrorReporter({
      clock: time.clock,
      scheduler: time.scheduler,
      appVersion: 'test',
      enqueue: (event) => queued.push({ atMs: time.clock.now(), event }),
    });

    for (const step of listAt(row, 'steps')) {
      await time.advanceTo(numberAt(step, 'atMs'));
      reporter.report(errorOf(step), sourceOf(textAt(step, 'source')));
    }
    await time.advanceTo(numberAt(row, 'untilMs'));
    reporter.dispose();

    const seen = queued.map(({ atMs, event }) => ({ atMs, ...event.payload }));
    const expected = listAt(row, 'expect').map((item) => fieldsOf(resolveRepeats(item), 'expect'));
    expect(seen).toHaveLength(expected.length);
    expected.forEach((want, index) => {
      expect(seen[index]).toMatchObject(want);
    });
  });
});

describe('the number of tracked errors', () => {
  it('stays bounded: the oldest quiet error leaves when a new one needs room', async () => {
    const time = manualTime();
    const queued: ClientEvent[] = [];
    const reporter = createClientErrorReporter({
      clock: time.clock,
      scheduler: time.scheduler,
      appVersion: 'test',
      enqueue: (event) => queued.push(event),
    });
    for (let index = 0; index <= MAX_TRACKED_ERRORS; index += 1) {
      reporter.report(new Error(`failure ${String(index)}`), 'query');
    }
    reporter.report(new Error('failure 0'), 'query');
    reporter.dispose();
    const oneOverTheLimit = MAX_TRACKED_ERRORS + 1;
    expect(queued).toHaveLength(oneOverTheLimit + 1);
  });
});
