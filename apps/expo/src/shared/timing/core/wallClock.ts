export function wallNow(): number {
  return Date.now();
}

export function nowIso(): string {
  return new Date(wallNow()).toISOString();
}

const LOADED_AT = wallNow();

export function appLoadedAt(): number {
  return LOADED_AT;
}
