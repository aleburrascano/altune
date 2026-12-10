const RECOVERY_WINDOW_MS = 300_000;

export interface RecoveryEntry {
  readonly recovery: true;
  readonly openedAt: number;
}

export function recoveryEntryAt(openedAtMs: number): RecoveryEntry {
  return { recovery: true, openedAt: openedAtMs };
}

function openedAtOf(state: unknown): number | null {
  if (typeof state !== 'object' || state === null) return null;
  if (!('recovery' in state) || state.recovery !== true) return null;
  if (!('openedAt' in state)) return null;
  const { openedAt } = state;
  return typeof openedAt === 'number' && Number.isFinite(openedAt) ? openedAt : null;
}

export function recoveryRemainingMs(state: unknown, nowMs: number): number {
  const openedAt = openedAtOf(state);
  if (openedAt === null || nowMs < openedAt) return 0;
  return Math.max(0, RECOVERY_WINDOW_MS - (nowMs - openedAt));
}

export function isRecoveryOpen(state: unknown, nowMs: number): boolean {
  return recoveryRemainingMs(state, nowMs) > 0;
}
