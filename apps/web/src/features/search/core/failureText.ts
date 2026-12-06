import type { FailureKind } from '@shared/failure';

export type FailedAction = 'search' | 'load' | 'save' | 'retry' | 'favourite' | 'clear history';

function reasonFor(kind: FailureKind): string {
  switch (kind) {
    case 'offline':
      return 'You seem to be offline.';
    case 'timeout':
      return 'The server took too long to answer.';
    case 'unauthorized':
      return 'Your session has ended. Sign in again.';
    case 'rate-limited':
      return 'Too many requests. Wait a moment.';
    case 'limit-reached':
    case 'conflict':
      return 'That is not allowed right now.';
    case 'server':
      return 'The server had a problem.';
    case 'not-found':
      return 'It could not be found.';
    case 'rejected':
    case 'unknown':
      return 'Something went wrong.';
  }
}

export function failureText(action: FailedAction, kind: FailureKind): string {
  return `Couldn't ${action}. ${reasonFor(kind)} Try again.`;
}
