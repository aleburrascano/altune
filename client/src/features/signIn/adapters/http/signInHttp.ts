import type { ApiClient } from '@shared/apiClient';
import { appVersion } from '@shared/device';
import { warn } from '@shared/log';

import { supabaseAuthReasons } from '@features/signIn/adapters/supabase/authErrors';
import { toFailureReportWire } from '@features/signIn/adapters/http/mapping';
import { thrownErrorDetail, type SignInFailureReason } from '@features/signIn/core/errors';
import type { AuthPort } from '@features/signIn/ports/ports';

const REPORT_TIMEOUT_MS = 5_000;

interface AuthPortDeps {
  client: Pick<ApiClient, 'apiSendWithoutSession'>;
}

export function createHttpAuthPort({ client }: AuthPortDeps): AuthPort {
  const { apiSendWithoutSession } = client;

  function postFailure(reason: SignInFailureReason): Promise<void> {
    return apiSendWithoutSession(
      '/v1/public/auth-failures',
      toFailureReportWire(reason, appVersion()),
      REPORT_TIMEOUT_MS,
    );
  }

  function reportSignInFailure(reason: SignInFailureReason): void {
    postFailure(reason).catch((error: unknown) => {
      warn('[auth] sign-in failure report not delivered', {
        reason,
        ...thrownErrorDetail(error),
      });
    });
  }

  return {
    ...supabaseAuthReasons,
    reportSignInFailure: (reason) => reportSignInFailure(reason),
  };
}
