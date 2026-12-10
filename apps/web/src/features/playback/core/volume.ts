export const FULL_VOLUME = 1;

const PERCENT = 100;

export function toVolume(value: number): number {
  if (Number.isNaN(value)) return 0;
  return Math.min(1, Math.max(0, value));
}

export function volumeLabel(volume: number): string {
  return `${String(Math.round(volume * PERCENT))}%`;
}
