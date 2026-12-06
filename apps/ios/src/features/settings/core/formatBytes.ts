const BYTES_PER_UNIT = 1024;
const ONE_DECIMAL_BELOW = 10;

export function formatBytes(bytes: number): string {
  if (bytes < BYTES_PER_UNIT) return `${bytes} B`;
  const units = ['KB', 'MB', 'GB'];
  let value = bytes / BYTES_PER_UNIT;
  let unit = 0;
  while (value >= BYTES_PER_UNIT && unit < units.length - 1) {
    value /= BYTES_PER_UNIT;
    unit += 1;
  }
  return `${value < ONE_DECIMAL_BELOW ? value.toFixed(1) : Math.round(value)} ${units[unit]}`;
}
