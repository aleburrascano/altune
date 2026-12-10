const SESSION_INACTIVITY_MS = 1_800_000;
const ID_RADIX = 36;
const ID_RANDOM_START = 2;
const ID_RANDOM_END = 10;

export function sessionRotates(lastActivityMs: number, nowMs: number): boolean {
  return nowMs - lastActivityMs > SESSION_INACTIVITY_MS;
}

export function makeSessionId(nowMs: number, random: number): string {
  const suffix = random.toString(ID_RADIX).slice(ID_RANDOM_START, ID_RANDOM_END);
  return `${nowMs.toString(ID_RADIX)}-${suffix}`;
}
