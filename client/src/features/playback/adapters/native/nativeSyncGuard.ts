interface PendingLoad {
  readonly generation: number;
  readonly targetIndex: number;
}

export interface NativeSyncGuard {
  beginNativeLoad(targetIndex: number): number;
  endNativeLoad(generation?: number): void;
  shouldApplyActiveIndex(index: number): boolean;
}

export function createNativeSyncGuard(): NativeSyncGuard {
  let generationSeq = 0;
  let pending: readonly PendingLoad[] = [];

  return {
    beginNativeLoad: (targetIndex) => {
      const generation = ++generationSeq;
      pending = [...pending, { generation, targetIndex }];
      return generation;
    },
    endNativeLoad: (generation) => {
      pending =
        generation == null
          ? Array.of<PendingLoad>()
          : pending.filter((p) => p.generation !== generation);
    },
    shouldApplyActiveIndex: (index) => {
      if (pending.length === 0) return true;

      const isPrimingTransient = index === 0 && pending.some((p) => p.targetIndex !== 0);
      if (isPrimingTransient) return false;

      pending = [];
      return true;
    },
  };
}
