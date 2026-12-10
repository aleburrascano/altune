const SECONDS_PER_MINUTE = 60;
const SECONDS_DIGITS = 2;

export function formatDuration(totalSeconds: number): string {
  const whole = Math.max(0, Math.floor(totalSeconds));
  const minutes = Math.floor(whole / SECONDS_PER_MINUTE);
  const seconds = whole % SECONDS_PER_MINUTE;
  return `${minutes}:${String(seconds).padStart(SECONDS_DIGITS, '0')}`;
}

export function countLabel(n: number, singular: string, plural = `${singular}s`): string {
  return n === 1 ? singular : plural;
}
