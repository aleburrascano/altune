import { useSyncExternalStore } from 'react';

import type { UserId } from '@shared/catalog';
import type { RecoveryUnlockSource } from '@features/signIn/core/recoveryUnlockSource';

export function useRecoveryUnlocked(
  recovery: RecoveryUnlockSource,
  userId: UserId | null,
): boolean {
  function isUnlocked(): boolean {
    return recovery.isUnlocked(userId);
  }
  return useSyncExternalStore(recovery.subscribe, isUnlocked, isUnlocked);
}
