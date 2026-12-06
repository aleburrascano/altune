import type { ApiFailureClass } from '@shared/failure';

export type AcquisitionFailureKind = ApiFailureClass;

export interface AcquisitionFailureDetails {
  kind: AcquisitionFailureKind;
  retryable: boolean;
  status?: number;
  code?: string;
  correlationId?: string;
  cause?: unknown;
}

export class AcquisitionFailure extends Error {
  readonly kind: AcquisitionFailureKind;
  readonly retryable: boolean;
  readonly status?: number;
  readonly code?: string;
  readonly correlationId?: string;

  constructor(message: string, details: AcquisitionFailureDetails) {
    super(message, details.cause === undefined ? undefined : { cause: details.cause });
    this.name = 'AcquisitionFailure';
    this.kind = details.kind;
    this.retryable = details.retryable;
    if (details.status !== undefined) this.status = details.status;
    if (details.code !== undefined) this.code = details.code;
    if (details.correlationId !== undefined) this.correlationId = details.correlationId;
  }
}

export function asAcquisitionFailure(error: unknown): AcquisitionFailure {
  if (error instanceof AcquisitionFailure) return error;
  const message = error instanceof Error ? error.message : String(error);
  return new AcquisitionFailure(message, { kind: 'unknown', retryable: false });
}
