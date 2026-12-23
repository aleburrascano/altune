const MS_PER_SECOND = 1_000;
const DIGITS_ONLY = /^\d+$/;

export function waitMsOf(header: string | null, now: number): number | undefined {
  if (header === null) return undefined;
  const text = header.trim();
  const wait = DIGITS_ONLY.test(text) ? Number(text) * MS_PER_SECOND : Date.parse(text) - now;
  return Number.isNaN(wait) ? undefined : Math.max(wait, 0);
}
