import { authApiReasons } from '@features/account/adapters/http/authErrors';
import type { AuthPort } from '@features/account/ports/ports';

type FailureReason = Parameters<AuthPort['reportSignInFailure']>[0];

export type MemoryAuthPort = AuthPort & { readonly reportedFailures: readonly FailureReason[] };

export function createMemoryAuthPort(): MemoryAuthPort {
  const reportedFailures: FailureReason[] = [];
  return {
    ...authApiReasons,
    reportedFailures,
    reportSignInFailure: (reason) => {
      reportedFailures.push(reason);
    },
  };
}
