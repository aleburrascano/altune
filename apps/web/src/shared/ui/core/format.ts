const SECONDS_PER_MINUTE = 60;
const SECOND_DIGITS = 2;
const BYTES_PER_STEP = 1000;
const SIZE_UNITS = ['byte', 'kilobyte', 'megabyte', 'gigabyte'] as const;

export function formatDuration(totalSeconds: number): string {
  const whole = Math.max(0, Math.floor(totalSeconds));
  const minutes = Math.floor(whole / SECONDS_PER_MINUTE);
  const seconds = String(whole % SECONDS_PER_MINUTE).padStart(SECOND_DIGITS, '0');
  return `${String(minutes)}:${seconds}`;
}

const DATE_FORMAT = new Intl.DateTimeFormat('en', { dateStyle: 'medium' });

export function formatDate(iso: string): string {
  const time = Date.parse(iso);
  return Number.isNaN(time) ? iso : DATE_FORMAT.format(time);
}

export function formatBytes(bytes: number): string {
  let value = Math.max(0, bytes);
  let step = 0;
  while (value >= BYTES_PER_STEP && step < SIZE_UNITS.length - 1) {
    value /= BYTES_PER_STEP;
    step += 1;
  }
  return new Intl.NumberFormat('en', {
    style: 'unit',
    unit: SIZE_UNITS[step],
    unitDisplay: 'short',
    maximumFractionDigits: step === 0 ? 0 : 1,
  }).format(value);
}
