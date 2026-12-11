import { strings } from '@generated/strings';
import type { FailureKind } from '@shared/failure';

export interface ReasonArgs {
  readonly reason: string;
}

export type FailedText = (args: ReasonArgs) => string;

export function failureReason(kind: FailureKind): string {
  switch (kind) {
    case 'offline':
      return strings.error.kind.offline.body;
    case 'timeout':
      return strings.error.kind.timeout.body;
    case 'unauthorized':
      return strings.error.kind.unauthorized.body;
    case 'rate-limited':
      return strings.error.kind.rateLimited.body;
    case 'limit-reached':
    case 'conflict':
      return strings.error.kind.notAllowed.body;
    case 'server':
      return strings.error.kind.server.body;
    case 'not-found':
      return strings.error.kind.notFound.body;
    case 'rejected':
    case 'unknown':
      return strings.error.kind.unknown.body;
  }
}
