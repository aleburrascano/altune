const CHANNELS = 3;
const BYTE_MAX = 255;
const HEX_RADIX = 16;
const HEX_DIGITS_PER_BYTE = 2;
const HEX_COLOR = /^#[0-9A-Fa-f]{6}$/;

function isUnit(number) {
  return typeof number === 'number' && number >= 0 && number <= 1;
}

function hexOf(bytes) {
  const digits = bytes.map((byte) => byte.toString(HEX_RADIX).padStart(HEX_DIGITS_PER_BYTE, '0'));
  return `#${digits.join('').toUpperCase()}`;
}

export function parseColor(value, label) {
  const fail = (reason) => {
    throw new Error(`${label}: ${reason}`);
  };
  if (value === null || typeof value !== 'object' || Array.isArray(value)) {
    fail('a color is an object with colorSpace, components and alpha (DTCG 2025.10)');
  }
  if (value.colorSpace !== 'srgb') {
    fail(`colorSpace ${JSON.stringify(value.colorSpace)} is not supported; only "srgb" is`);
  }
  const { components, alpha = 1, hex } = value;
  if (!Array.isArray(components) || components.length !== CHANNELS || !components.every(isUnit)) {
    fail('components must be three numbers from 0 to 1');
  }
  if (!isUnit(alpha)) {
    fail('alpha must be a number from 0 to 1');
  }
  const bytes = components.map((component) => Math.round(component * BYTE_MAX));
  const derived = hexOf(bytes);
  if (hex !== undefined && (!HEX_COLOR.test(hex) || hex.toUpperCase() !== derived)) {
    fail(`hex ${JSON.stringify(hex)} does not match its components, which give ${derived}`);
  }
  return { bytes, alpha, hex: derived, components };
}

export function colorText(color, separator = ',') {
  if (color.alpha === 1) {
    return color.hex;
  }
  const [red, green, blue] = color.bytes;
  return `rgba(${[red, green, blue, color.alpha].join(separator)})`;
}
