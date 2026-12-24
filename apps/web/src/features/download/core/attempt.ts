export type Attempt = number | null;

export function attemptOf(value: unknown): Attempt {
  return typeof value === 'number' && Number.isInteger(value) && value > 0 ? value : null;
}
