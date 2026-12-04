import { supabaseAuthReasons } from '@features/account/adapters/supabase/authErrors';
import type { AuthPort } from '@features/account/ports/ports';

type FailureReason = Parameters<AuthPort['reportSignInFailure']>[0];

export type MemoryAuthPort = AuthPort & { readonly reportedFailures: readonly FailureReason[] };

export function createMemoryAuthPort(): MemoryAuthPort {
  const reportedFailures: FailureReason[] = [];
  return {
    ...supabaseAuthReasons,
    reportedFailures,
    reportSignInFailure: (reason) => {
      reportedFailures.push(reason);
    },
  };
}
