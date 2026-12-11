import { createPkcePair } from '@shared/auth/adapters/crypto/pkce';
import { describe, expect, it } from 'vitest';

const BASE64URL = /^[A-Za-z0-9_-]{43}$/;
const HEX_VERIFIER = /^[0-9a-f]{64}$/;

async function sha256Base64Url(text: string): Promise<string> {
  const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(text));
  return btoa(String.fromCharCode(...new Uint8Array(digest)))
    .replaceAll('+', '-')
    .replaceAll('/', '_')
    .replaceAll('=', '');
}

describe('createPkcePair', () => {
  it('makes a hex verifier whose challenge is the unpadded base64url SHA-256 of it', async () => {
    const { verifier, challenge } = await createPkcePair();

    expect(verifier).toMatch(HEX_VERIFIER);
    expect(challenge).toMatch(BASE64URL);
    expect(challenge).toBe(await sha256Base64Url(verifier));
  });

  it('makes a different verifier every time', async () => {
    const first = await createPkcePair();
    const second = await createPkcePair();

    expect(first.verifier).not.toBe(second.verifier);
  });
});
