import type { TrackKey } from '@shared/catalog';

const RECOVERY_ATTEMPTS_PER_TRACK = 2;

const RECOVERY_COOLDOWN_BASE_MS = 30_000;

const MS_PER_MINUTE = 60_000;

const RECOVERY_MEMORY_MINUTES = 10;

const RECOVERY_MEMORY_MS = RECOVERY_MEMORY_MINUTES * MS_PER_MINUTE;

const COOLDOWN_GROWTH_FACTOR = 2;

const MAX_TRACKED_RECOVERIES = 64;

interface RecoveryRun {
  attempts: number;
  lastAttemptAt: number;
}

export interface RecoveryBudget {
  claim(key: TrackKey, now: number): boolean;
  reset(): void;
}

function hasSettled(run: RecoveryRun, now: number): boolean {
  const elapsed = now - run.lastAttemptAt;
  return elapsed < 0 || elapsed >= RECOVERY_MEMORY_MS;
}

function cooldownMs(attempts: number): number {
  if (attempts < RECOVERY_ATTEMPTS_PER_TRACK) return 0;
  const doubledPerExtraAttempt =
    RECOVERY_COOLDOWN_BASE_MS * COOLDOWN_GROWTH_FACTOR ** (attempts - RECOVERY_ATTEMPTS_PER_TRACK);
  return Math.min(doubledPerExtraAttempt, RECOVERY_MEMORY_MS);
}

function isCoolingDown(run: RecoveryRun, now: number): boolean {
  return now - run.lastAttemptAt < cooldownMs(run.attempts);
}

export function createRecoveryBudget(): RecoveryBudget {
  const recoveryRuns = new Map<TrackKey, RecoveryRun>();

  function forgetSettledRuns(now: number): void {
    for (const [key, run] of recoveryRuns) {
      if (hasSettled(run, now)) recoveryRuns.delete(key);
    }
  }

  function claim(key: TrackKey, now: number): boolean {
    forgetSettledRuns(now);
    const run = recoveryRuns.get(key);
    if (run !== undefined && isCoolingDown(run, now)) return false;
    if (run === undefined && recoveryRuns.size >= MAX_TRACKED_RECOVERIES) return false;
    recoveryRuns.set(key, { attempts: (run?.attempts ?? 0) + 1, lastAttemptAt: now });
    return true;
  }

  return { claim, reset: () => recoveryRuns.clear() };
}
