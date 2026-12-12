import { ApiError, correlationIdOf, HTTP_UNAUTHORIZED, isAbort } from '@shared/failure';
import type { ClientErrorFields, Id } from '@shared/telemetry/core/events';
import { optionalId } from '@shared/telemetry/core/events';

const MAX_MESSAGE_LENGTH = 500;
const MAX_STACK_LENGTH = 4_000;
export const DEDUPE_WINDOW_MS = 60_000;
export const MAX_TRACKED_ERRORS = 50;
const DEDUPE_STACK_HEAD_LENGTH = 200;
const CANCELLED_QUERY_NAME = 'CancelledError';

export type ClientErrorSource =
  | 'uncaught'
  | 'unhandled_rejection'
  | 'boundary'
  | 'query'
  | 'mutation'
  | 'playback';

export type ErrorKind = 'failure' | 'cancelled' | 'session_ended';

export interface ErrorFacts {
  readonly message: string;
  readonly stack?: string | undefined;
  readonly correlationId?: string | undefined;
}

const FILTERED_SOURCES: ReadonlySet<ClientErrorSource> = new Set<ClientErrorSource>([
  'query',
  'mutation',
]);

export function kindOfError(error: unknown): ErrorKind {
  if (isAbort(error) || (error instanceof Error && error.name === CANCELLED_QUERY_NAME)) {
    return 'cancelled';
  }
  if (error instanceof ApiError && error.status === HTTP_UNAUTHORIZED) return 'session_ended';
  return 'failure';
}

export function isReported(source: ClientErrorSource, kind: ErrorKind): boolean {
  return kind === 'failure' || !FILTERED_SOURCES.has(source);
}

export function factsOf(error: unknown): ErrorFacts {
  if (error instanceof Error) {
    return { message: error.message, stack: error.stack, correlationId: correlationIdOf(error) };
  }
  return { message: String(error) };
}

function trimmed(text: string, max: number): string {
  return text.length > max ? `${text.slice(0, max)}…` : text;
}

const CORRELATION_ID_PATTERN = /^[A-Za-z0-9_-]+$/;

function requestCorrelationId(raw: string | undefined): Id<'correlation_id'> | undefined {
  if (raw === undefined || !CORRELATION_ID_PATTERN.test(raw)) return undefined;
  return optionalId('correlation_id', raw) ?? undefined;
}

export function clientErrorPayload(
  source: ClientErrorSource,
  facts: ErrorFacts,
  appVersion: string,
): ClientErrorFields {
  const correlationId = requestCorrelationId(facts.correlationId);
  return {
    source,
    message: trimmed(facts.message, MAX_MESSAGE_LENGTH),
    app_version: optionalId('app_version', appVersion),
    ...(facts.stack === undefined ? undefined : { stack: trimmed(facts.stack, MAX_STACK_LENGTH) }),
    ...(correlationId === undefined ? undefined : { correlation_id: correlationId }),
  };
}

export function dedupeKey(source: ClientErrorSource, facts: ErrorFacts): string {
  return [
    source,
    trimmed(facts.message, MAX_MESSAGE_LENGTH),
    (facts.stack ?? '').slice(0, DEDUPE_STACK_HEAD_LENGTH),
  ].join('\n');
}

export function isInsideWindow(windowStartMs: number, nowMs: number): boolean {
  const elapsed = nowMs - windowStartMs;
  return elapsed >= 0 && elapsed < DEDUPE_WINDOW_MS;
}
