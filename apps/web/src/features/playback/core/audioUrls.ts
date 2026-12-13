const MS_PER_MINUTE = 60_000;
const REFRESH_MARGIN_MINUTES = 5;
const REFRESH_MARGIN_MS = REFRESH_MARGIN_MINUTES * MS_PER_MINUTE;

export interface AudioUrl {
  readonly trackId: string;
  readonly url: string;
  readonly expiresAt: number;
  readonly version: string;
}

export function isUsable(expiresAt: number, now: number): boolean {
  return expiresAt - now > REFRESH_MARGIN_MS;
}

export function refreshDelayMs(expiries: readonly number[], now: number): number | null {
  if (expiries.length === 0) return null;
  const soonest = Math.min(...expiries);
  return Math.max(soonest - REFRESH_MARGIN_MS - now, 0);
}

export function originOf(url: string): string | null {
  const parsed = URL.canParse(url) ? new URL(url) : null;
  return parsed?.protocol === 'https:' ? parsed.origin : null;
}
