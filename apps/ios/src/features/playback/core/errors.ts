import {
  ApiError,
  NetworkError,
  failureKindOf,
  kindOfStatus,
  type FailureKind,
  unhandled,
} from '@shared/failure';
import type { PlaybackErrorKind } from '@shared/catalog';
import { warn } from '@shared/log';

function playbackKindOfFailure(kind: FailureKind): PlaybackErrorKind {
  switch (kind) {
    case 'unauthorized':
      return 'auth';
    case 'not-found':
      return 'not_found';
    case 'offline':
    case 'timeout':
    case 'rate-limited':
    case 'server':
      return 'network';
    case 'conflict':
    case 'limit-reached':
    case 'rejected':
    case 'contract':
    case 'unknown':
      return 'unknown';
    default:
      return unhandled(kind);
  }
}

export class QueueRejectedError extends Error {
  constructor(
    readonly code: string,
    options?: ErrorOptions,
  ) {
    super(`queue save rejected: ${code}`, options);
    this.name = 'QueueRejectedError';
  }
}

function playbackKindOfStatus(status: number): PlaybackErrorKind {
  return playbackKindOfFailure(kindOfStatus(status));
}

const NETWORK_NATIVE_CODES: ReadonlySet<string> = new Set([
  'android-io-network-connection-failed',
  'android-io-network-connection-timeout',
  'android-timeout',
  'ios_not_connected_to_internet',
]);
const NOT_FOUND_NATIVE_CODES: ReadonlySet<string> = new Set(['android-io-file-not-found']);
const DECODE_NATIVE_CODES: ReadonlySet<string> = new Set(['ios_track_unplayable']);
const DECODE_NATIVE_PREFIXES = ['android-parsing-', 'android-decoding-'];

function isDecodeNativeCode(code: string): boolean {
  return DECODE_NATIVE_CODES.has(code) || DECODE_NATIVE_PREFIXES.some((p) => code.startsWith(p));
}

const NATIVE_BAD_HTTP_STATUS_CODE = 'android-io-bad-http-status';

const HTTP_STATUS_IN_MESSAGE = /\bresponse code:?\s*(\d{3})\b/i;

function badHttpStatusKind(message: string): PlaybackErrorKind {
  const status = HTTP_STATUS_IN_MESSAGE.exec(message)?.[1];
  return status === undefined ? 'network' : playbackKindOfStatus(Number(status));
}

export function classifyNativePlaybackError(code: string, message: string): PlaybackErrorKind {
  if (code === NATIVE_BAD_HTTP_STATUS_CODE) return badHttpStatusKind(message);
  return nativeCodeKind(code);
}

function nativeCodeKind(code: string): PlaybackErrorKind {
  if (NETWORK_NATIVE_CODES.has(code)) return 'network';
  if (NOT_FOUND_NATIVE_CODES.has(code)) return 'not_found';
  if (isDecodeNativeCode(code)) return 'decode';
  return 'unknown';
}

export function classifyPlaybackFailure(err: unknown): PlaybackErrorKind {
  if (err instanceof NetworkError) return 'network';
  if (err instanceof ApiError) return playbackKindOfFailure(failureKindOf(err));
  if (typeof err !== 'object' || err === null || !('code' in err)) return 'unknown';
  if (typeof err.code !== 'string') return 'unknown';
  const message = 'message' in err && typeof err.message === 'string' ? err.message : '';
  return classifyNativePlaybackError(err.code, message);
}

const MAX_MESSAGE_LENGTH = 500;
const REDACTED = '[redacted]';
const URL_PATTERN = /\b[a-z][a-z0-9+.-]*:\/\/[^\s"'<>]+/gi;
const JWT_PATTERN = /\beyJ[\w-]*\.[\w-]+\.[\w-]*/g;
const AUTH_SCHEME_CREDENTIAL_PATTERN = /\b(bearer|basic)\s+[\w.~+/=-]+/gi;
const QUERY_STRING_PATTERN = /\?[^\s?#"'<>]*=[^\s"'<>]*/g;
const SECRET_ASSIGNMENT_PATTERN =
  /\b([\w-]*(?:token|signature|secret|password|credential|authorization|session|api[-_]?key)[\w-]*)(\s*[=:]\s*)[^\s&"',;]+/gi;
const REDACTIONS: readonly [RegExp, string][] = [
  [URL_PATTERN, '[redacted url]'],
  [JWT_PATTERN, REDACTED],
  [AUTH_SCHEME_CREDENTIAL_PATTERN, `$1 ${REDACTED}`],
  [QUERY_STRING_PATTERN, `?${REDACTED}`],
  [SECRET_ASSIGNMENT_PATTERN, `$1$2${REDACTED}`],
];

export function redactPlaybackErrorMessage(message: string): string {
  let redacted = message;
  for (const [pattern, replacement] of REDACTIONS) {
    redacted = redacted.replace(pattern, replacement);
  }
  return redacted.slice(0, MAX_MESSAGE_LENGTH);
}

export interface RedactedPlaybackFailure {
  readonly kind: PlaybackErrorKind;
  readonly message: string;
}

function failureText(err: unknown): string {
  if (err instanceof Error) return err.message;
  return typeof err === 'string' ? err : `non-Error rejection: ${typeof err}`;
}

export function redactedPlaybackFailure(err: unknown): RedactedPlaybackFailure {
  return {
    kind: classifyPlaybackFailure(err),
    message: redactPlaybackErrorMessage(failureText(err)),
  };
}

type PlaybackLogValue = string | number | boolean | null | undefined | readonly string[];

type PlaybackLogContext = Readonly<Record<string, PlaybackLogValue>>;

export function warnPlayback(message: string, context: PlaybackLogContext, err: unknown): void {
  warn(`[playback] ${message}`, { ...context, error: redactedPlaybackFailure(err) });
}
