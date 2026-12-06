const MAX_EXPONENT = 30;
const EXPONENT_BASE = 2;
const HALF_DIVISOR = 2;

export function clampedExponent(attempt: number, floor: number): number {
  return Math.min(Math.max(attempt, floor), MAX_EXPONENT);
}

export function equalJitterMs(
  baseMs: number,
  capMs: number,
  exponent: number,
  random: number,
): number {
  const ceiling = Math.min(capMs, baseMs * EXPONENT_BASE ** exponent);
  const half = ceiling / HALF_DIVISOR;
  return Math.round(half + random * half);
}
