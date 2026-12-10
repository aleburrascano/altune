import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';

export type Theme = 'light' | 'dark';

export function generatedTokensCss(): string {
  return readFileSync(resolve(process.cwd(), 'src/generated/tokens.css'), 'utf8');
}

interface Rgb {
  readonly red: number;
  readonly green: number;
  readonly blue: number;
}

const COLOR_TOKEN_LINE = /^\s*--color-([\w-]+):\s*light-dark\((.+),\s*(.+)\);$/gm;
const HEX_COLOR = /^#([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$/i;
const RGBA_COLOR = /^rgba\(\s*(\d+),\s*(\d+),\s*(\d+),\s*([\d.]+)\)$/;
const HEX_RADIX = 16;
const CHANNEL_MAX = 255;
const LINEAR_KNEE = 0.03928;
const LINEAR_SLOPE = 12.92;
const GAMMA_OFFSET = 0.055;
const GAMMA_SCALE = 1.055;
const GAMMA = 2.4;
const RED_WEIGHT = 0.2126;
const GREEN_WEIGHT = 0.7152;
const BLUE_WEIGHT = 0.0722;
const FLARE = 0.05;

export function colorTokens(css: string): ReadonlyMap<string, Readonly<Record<Theme, string>>> {
  const tokens = new Map<string, Readonly<Record<Theme, string>>>();
  for (const match of css.matchAll(COLOR_TOKEN_LINE)) {
    const [, name, light, dark] = match;
    if (name !== undefined && light !== undefined && dark !== undefined) {
      tokens.set(name, { light: light.trim(), dark: dark.trim() });
    }
  }
  return tokens;
}

function parseOpaque(value: string): Rgb | null {
  const hex = HEX_COLOR.exec(value);
  if (hex === null) return null;
  return {
    red: Number.parseInt(hex[1] ?? '', HEX_RADIX),
    green: Number.parseInt(hex[2] ?? '', HEX_RADIX),
    blue: Number.parseInt(hex[3] ?? '', HEX_RADIX),
  };
}

function over(foreground: string, background: Rgb): Rgb | null {
  const opaque = parseOpaque(foreground);
  if (opaque !== null) return opaque;
  const rgba = RGBA_COLOR.exec(foreground);
  if (rgba === null) return null;
  const alpha = Number(rgba[4]);
  function mix(top: string | undefined, below: number): number {
    return Number(top) * alpha + below * (1 - alpha);
  }
  return {
    red: mix(rgba[1], background.red),
    green: mix(rgba[2], background.green),
    blue: mix(rgba[3], background.blue),
  };
}

function linear(channel: number): number {
  const unit = channel / CHANNEL_MAX;
  return unit <= LINEAR_KNEE ? unit / LINEAR_SLOPE : ((unit + GAMMA_OFFSET) / GAMMA_SCALE) ** GAMMA;
}

function luminance(color: Rgb): number {
  return (
    RED_WEIGHT * linear(color.red) +
    GREEN_WEIGHT * linear(color.green) +
    BLUE_WEIGHT * linear(color.blue)
  );
}

export function contrastRatio(foreground: string, background: string): number {
  const base = parseOpaque(background);
  if (base === null) throw new Error(`background ${background} is not an opaque hex colour`);
  const top = over(foreground, base);
  if (top === null) throw new Error(`foreground ${foreground} is not a hex or rgba colour`);
  const [lighter = 0, darker = 0] = [luminance(top), luminance(base)].sort((a, b) => b - a);
  return (lighter + FLARE) / (darker + FLARE);
}
