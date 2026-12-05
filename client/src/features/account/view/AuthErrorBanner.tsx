import type { ReactElement } from 'react';

import { Banner } from '@shared/ui';

import { authErrorText, type AuthErrorReason } from '@features/account/core/errors';

type AuthErrorBannerState =
  | { kind: 'error'; reason: AuthErrorReason }
  | { kind: 'idle' | 'pending' | 'sent' | 'ok' | 'cancelled' };

interface AuthErrorBannerProps {
  state: AuthErrorBannerState;
  generic: string;
  testID?: string;
}

export function AuthErrorBanner({
  state,
  generic,
  testID = 'auth-error',
}: AuthErrorBannerProps): ReactElement | null {
  if (state.kind !== 'error') return null;
  return (
    <Banner testID={testID} tone="danger" surface="auth.error">
      {authErrorText(state.reason, generic)}
    </Banner>
  );
}
