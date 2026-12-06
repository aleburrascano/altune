export function wallNow(): number {
  return Date.now();
}

export function nowIso(): string {
  return new Date(wallNow()).toISOString();
}
