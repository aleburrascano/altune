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

const PAGE_ORIGIN_NAME = 'page origin';

export type BuildMode = 'dev' | 'release';

export type AppSurface = 'web' | 'native' | 'prerender';

export type ApiBaseSource =
  | { kind: 'configured'; mode: BuildMode; value: string | undefined }
  | { kind: 'page-origin'; origin: string | null };

function nameOf(source: ApiBaseSource): string {
  return source.kind === 'configured' ? API_URL_VAR : PAGE_ORIGIN_NAME;
}

function modeOf(source: ApiBaseSource): BuildMode {
  return source.kind === 'configured' ? source.mode : 'release';
}

function valueOf(source: ApiBaseSource): string | null | undefined {
  return source.kind === 'configured' ? source.value : source.origin;
}

function missingApiBase(source: ApiBaseSource): string {
  if (source.kind === 'page-origin') {
    throw new Error(
      'A release web build takes its API base from the page origin, and there is none',
    );
  }
  if (source.mode === 'dev') return DEFAULT_BASE;
  throw new Error(`Missing required environment variable ${API_URL_VAR}`);
}

function assertWellFormed(value: string, source: ApiBaseSource): void {
  if (API_BASE_SHAPE.test(value)) return;
  throw new Error(`Invalid ${nameOf(source)} "${value}": expected http(s)://host[:port][/path]`);
}

function assertSecure(value: string, source: ApiBaseSource): void {
  if (modeOf(source) === 'dev' || !sendsPlaintextOffDevice(value)) return;
  throw new Error(
    `Insecure ${nameOf(source)} "${value}": a release build requires https:// for a remote host`,
  );
}

export function resolveApiBase(source: ApiBaseSource): string {
  const value = valueOf(source);
  if (value == null || value === '') return missingApiBase(source);
  assertWellFormed(value, source);
  assertSecure(value, source);
  return value;
}

export function apiBaseSource(
  configured: string | undefined,
  mode: BuildMode,
  surface: AppSurface,
  pageOrigin: string | null,
): ApiBaseSource {
  if (surface === 'prerender') return { kind: 'configured', mode: 'dev', value: undefined };
  if (mode === 'release' && surface === 'web') return { kind: 'page-origin', origin: pageOrigin };
  return { kind: 'configured', mode, value: configured };
}
