const SECONDS_PER_MINUTE = 60;
const SECOND_DIGITS = 2;

export function formatDuration(totalSeconds: number): string {
  const whole = Math.max(0, Math.floor(totalSeconds));
  const minutes = Math.floor(whole / SECONDS_PER_MINUTE);
  const seconds = String(whole % SECONDS_PER_MINUTE).padStart(SECOND_DIGITS, '0');
  return `${String(minutes)}:${seconds}`;
}

export function countLabel(count: number, noun: string): string {
  return count === 1 ? `${String(count)} ${noun}` : `${String(count)} ${noun}s`;
}
