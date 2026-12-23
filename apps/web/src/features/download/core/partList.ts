import type { LifecycleState } from '@features/download/core/lifecycle';
import { rowsOf } from '@features/download/core/lifecycle';
import { isRunning } from '@features/download/core/phase';

export interface PartList {
  readonly runningAtLeast: number;
}

export type Unlisted = 'none' | 'shown' | 'unshown';

export function partListOf(listedCount: number, endedSince: number): PartList {
  return { runningAtLeast: listedCount + 1 - endedSince };
}

export function afterEnd(part: PartList | null): PartList | null {
  return part === null ? null : { runningAtLeast: part.runningAtLeast - 1 };
}

export function unlistedOf(state: LifecycleState, part: PartList | null): Unlisted {
  if (part === null) return 'none';
  const shownRunning = rowsOf(state).filter(([, { phase }]) => isRunning(phase)).length;
  return shownRunning < part.runningAtLeast ? 'unshown' : 'shown';
}
