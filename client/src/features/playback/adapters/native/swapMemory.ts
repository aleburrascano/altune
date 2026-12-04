import type { TrackId } from '@shared/catalog';

export interface SwapMemory {
  has(trackId: TrackId): boolean;
  add(trackId: TrackId): void;
  forget(trackId: TrackId): void;
  clear(): void;
}

export function createSwapMemory(): SwapMemory {
  const swappedToLocal = new Set<string>();
  return {
    has: (trackId) => swappedToLocal.has(trackId),
    add: (trackId) => {
      swappedToLocal.add(trackId);
    },
    forget: (trackId) => {
      swappedToLocal.delete(trackId);
    },
    clear: () => swappedToLocal.clear(),
  };
}
