import type { ApiErrorCode } from '@shared/failure/core/apiErrorCodes';
import { API_ERROR_CODES } from '@shared/failure/core/apiErrorCodes';
import type { FailureKind } from '@shared/failure/core/failureKind';
import { kindOfCode, kindOfStatus } from '@shared/failure/core/failureKind';

interface RefusalFacts {
  readonly title?: string | undefined;
  readonly waitMs?: number | undefined;
}

export class ApiError extends Error {
  readonly status: number;
  readonly code: string | undefined;
  readonly correlationId: string | undefined;
  readonly title: string | undefined;
  readonly waitMs: number | undefined;

  constructor(
    status: number,
    message: string,
    code: string | undefined,
    correlationId?: string,
    { title, waitMs }: RefusalFacts = {},
  ) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    this.correlationId = correlationId;
    this.title = title;
    this.waitMs = waitMs;
  }
}

export function correlationIdOf(error: unknown): string | undefined {
  return error instanceof ApiError ? error.correlationId : undefined;
}

export type NetworkFailureKind = 'timeout' | 'unreachable';

export class NetworkFailure extends Error {
  readonly failure: NetworkFailureKind;

  constructor(failure: NetworkFailureKind, message: string) {
    super(message);
    this.name = 'NetworkFailure';
    this.failure = failure;
  }
}

export class ContractError extends Error {
  readonly at: string;

  constructor(at: string, message: string) {
    super(`${at}: ${message}`);
    this.name = 'ContractError';
    this.at = at;
  }
}

function knownCode(code: string | undefined): ApiErrorCode | undefined {
  return API_ERROR_CODES.find((candidate) => candidate === code);
}

function kindOfApiError(error: ApiError): FailureKind {
  const code = knownCode(error.code);
  return code === undefined ? kindOfStatus(error.status) : kindOfCode(code);
}

function kindOfNetworkFailure(error: NetworkFailure): FailureKind {
  return error.failure === 'timeout' ? 'timeout' : 'offline';
}

export function failureKindOf(error: unknown): FailureKind {
  if (error instanceof ApiError) return kindOfApiError(error);
  if (error instanceof NetworkFailure) return kindOfNetworkFailure(error);
  return 'unknown';
}

export function isAbort(error: unknown): boolean {
  return error instanceof Error && error.name === 'AbortError';
}
