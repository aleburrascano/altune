export function publicEnv(value: unknown): string | undefined {
  return typeof value === 'string' ? value : undefined;
}
