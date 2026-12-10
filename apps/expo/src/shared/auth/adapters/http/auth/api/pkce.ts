import * as Crypto from 'expo-crypto';

const VERIFIER_BYTES = 32;
const HEX_RADIX = 16;
const HEX_DIGITS_PER_BYTE = 2;
const PLUS = /\+/g;
const SLASH = /\//g;
const PADDING = /=+$/;

export interface PkcePair {
  verifier: string;
  challenge: string;
}

function toHex(bytes: Uint8Array): string {
  return Array.from(bytes, (byte) =>
    byte.toString(HEX_RADIX).padStart(HEX_DIGITS_PER_BYTE, '0'),
  ).join('');
}

function base64Url(base64: string): string {
  return base64.replace(PLUS, '-').replace(SLASH, '_').replace(PADDING, '');
}

export async function createPkcePair(): Promise<PkcePair> {
  const verifier = toHex(Crypto.getRandomBytes(VERIFIER_BYTES));
  const digest = await Crypto.digestStringAsync(Crypto.CryptoDigestAlgorithm.SHA256, verifier, {
    encoding: Crypto.CryptoEncoding.BASE64,
  });
  return { verifier, challenge: base64Url(digest) };
}
