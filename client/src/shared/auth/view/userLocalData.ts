import type { QueryClient } from '@tanstack/react-query';

import type { SessionLifecycle } from '@shared/session';

import type { SessionExpiry } from '@shared/auth/core/sessionExpired';

export function forgetPreviousUsersLocalData(
  queryClient: QueryClient,
  session: Pick<SessionLifecycle, 'runSignOutCleanups'>,
  expiry: Pick<SessionExpiry, 'clearSessionExpired'>,
): void {
  queryClient.clear();
  expiry.clearSessionExpired();
  session.runSignOutCleanups();
}
