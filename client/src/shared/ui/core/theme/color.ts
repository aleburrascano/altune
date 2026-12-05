const HEX_RED_START = 0;
const HEX_GREEN_START = 2;
const HEX_BLUE_START = 4;
const HEX_CHANNEL_WIDTH = 2;
const HEX_RADIX = 16;

function hexChannel(value: string, start: number): number {
  return parseInt(value.slice(start, start + HEX_CHANNEL_WIDTH), HEX_RADIX);
}

export function withAlpha(hex: string, alpha: number): string {
  const value = hex.replace('#', '');
  const r = hexChannel(value, HEX_RED_START);
  const g = hexChannel(value, HEX_GREEN_START);
  const b = hexChannel(value, HEX_BLUE_START);
  return `rgba(${r},${g},${b},${alpha})`;
}
