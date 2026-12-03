import type { UserId } from '@shared/catalog';

export interface RecoveryUnlockSource {
  subscribe: (listener: () => void) => () => void;
  isUnlocked: (userId: UserId | null) => boolean;
  clear: () => void;
}
