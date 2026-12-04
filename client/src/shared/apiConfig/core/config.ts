const DEFAULT_BASE = 'http://127.0.0.1:8000';

export const REQUEST_TIMEOUT_MS = 15_000;

export const LONG_REQUEST_TIMEOUT_MS = 90_000;

const API_URL_VAR = 'EXPO_PUBLIC_API_URL';

const API_BASE_SHAPE = /^https?:\/\/[^\s/?#]+(\/[^\s?#]*[^\s/?#])?$/;

const INSECURE_SCHEME = 'http://';

const ON_DEVICE_AUTHORITY = /^(localhost|127\.0\.0\.1|\[::1\])(:\d+)?(\/|$)/;

function sendsPlaintextOffDevice(value: string): boolean {
  if (!value.startsWith(INSECURE_SCHEME)) return false;
  return !ON_DEVICE_AUTHORITY.test(value.slice(INSECURE_SCHEME.length));
}

export type BuildMode = 'dev' | 'release';

function missingApiBase(mode: BuildMode): string {
  if (mode === 'dev') return DEFAULT_BASE;
  throw new Error(`Missing required environment variable ${API_URL_VAR}`);
}

function assertWellFormed(value: string): void {
  if (API_BASE_SHAPE.test(value)) return;
  throw new Error(`Invalid ${API_URL_VAR} "${value}": expected http(s)://host[:port][/path]`);
}

function assertSecure(value: string, mode: BuildMode): void {
  if (mode === 'dev' || !sendsPlaintextOffDevice(value)) return;
  throw new Error(
    `Insecure ${API_URL_VAR} "${value}": a release build requires https:// for a remote host`,
  );
}

export function resolveApiBase(value: string | undefined, mode: BuildMode): string {
  if (value == null || value === '') return missingApiBase(mode);
  assertWellFormed(value);
  assertSecure(value, mode);
  return value;
}

export function apiBaseSource(
  configured: string | undefined,
  mode: BuildMode,
  pageOrigin: string | null,
): string | undefined {
  return mode === 'release' && pageOrigin != null && pageOrigin !== '' ? pageOrigin : configured;
}
