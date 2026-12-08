import type { PkcePair } from '@shared/auth/ports/pkce';

const VERIFIER_BYTES = 32;
const HEX_RADIX = 16;
const HEX_DIGITS_PER_BYTE = 2;
const PLUS = /\+/g;
const SLASH = /\//g;
const PADDING = /=+$/;

function toHex(bytes: Uint8Array): string {
  return Array.from(bytes, (byte) =>
    byte.toString(HEX_RADIX).padStart(HEX_DIGITS_PER_BYTE, '0'),
  ).join('');
}

function base64Url(bytes: Uint8Array): string {
  return btoa(String.fromCharCode(...bytes))
    .replace(PLUS, '-')
    .replace(SLASH, '_')
    .replace(PADDING, '');
}

export async function createPkcePair(): Promise<PkcePair> {
  const verifier = toHex(crypto.getRandomValues(new Uint8Array(VERIFIER_BYTES)));
  const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(verifier));
  return { verifier, challenge: base64Url(new Uint8Array(digest)) };
}
