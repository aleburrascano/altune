import type { ClientErrorSource } from '@shared/telemetry/core/clientErrors';

export interface ErrorEventLike {
  readonly error?: unknown;
  readonly message?: string;
}

export interface RejectionEventLike {
  readonly reason: unknown;
}

export interface ErrorTarget {
  addEventListener(type: 'error', listener: (event: ErrorEventLike) => void): void;
  addEventListener(type: 'unhandledrejection', listener: (event: RejectionEventLike) => void): void;
  removeEventListener(type: 'error', listener: (event: ErrorEventLike) => void): void;
  removeEventListener(
    type: 'unhandledrejection',
    listener: (event: RejectionEventLike) => void,
  ): void;
}

export type ReportError = (error: unknown, source: ClientErrorSource) => void;

export function installWindowErrorReporting(target: ErrorTarget, report: ReportError): () => void {
  function onError(event: ErrorEventLike): void {
    report(event.error ?? new Error(event.message ?? 'window error'), 'uncaught');
  }
  function onRejection(event: RejectionEventLike): void {
    report(event.reason, 'unhandled_rejection');
  }
  target.addEventListener('error', onError);
  target.addEventListener('unhandledrejection', onRejection);
  return () => {
    target.removeEventListener('error', onError);
    target.removeEventListener('unhandledrejection', onRejection);
  };
}
