const MS_PER_MINUTE = 60_000;

const QUARTER_HOUR = 15;
const HALF_HOUR = 30;
const THREE_QUARTER_HOUR = 45;
const HOUR = 60;

export const SLEEP_MINUTES: readonly number[] = [QUARTER_HOUR, HALF_HOUR, THREE_QUARTER_HOUR, HOUR];

export function sleepEndsAt(now: number, minutes: number): number {
  return now + minutes * MS_PER_MINUTE;
}

export function minutesLeft(endsAt: number, now: number): number {
  return Math.max(0, Math.ceil((endsAt - now) / MS_PER_MINUTE));
}

export function hasElapsed(endsAt: number, now: number): boolean {
  return endsAt - now <= 0;
}

export function nextCheckMs(endsAt: number, now: number): number {
  const remaining = endsAt - now;
  if (remaining <= 0) return 0;
  return ((remaining - 1) % MS_PER_MINUTE) + 1;
}

export function sleepValueLabel(minutes: number | null): string {
  return minutes === null ? 'Off' : `${String(minutes)} min left`;
}

export function sleepSubtitle(minutes: number | null): string | null {
  return minutes === null ? null : `Pausing in ${String(minutes)} min`;
}
