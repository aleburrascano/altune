import { useSyncExternalStore } from 'react';

import { useAuthServices } from '@shared/auth/view/AuthProvider';

export function useSessionExpired(): boolean {
  const { expiry } = useAuthServices();
  return useSyncExternalStore(
    expiry.subscribeSessionExpired,
    expiry.getSessionExpired,
    expiry.getSessionExpired,
  );
}
