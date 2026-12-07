import type { AuthClientParts, PkcePair } from '@shared/auth';
import { memoryStorage } from '@testing/memoryStorage';
import type { MemoryStorage } from '@testing/memoryStorage';
import { scriptedFetch } from '@testing/scriptedFetch';
import type { ScriptedFetch, ScriptedReply } from '@testing/scriptedFetch';

export const FIXED_PKCE: PkcePair = {
  verifier: 'verifier-0123456789012345678901234567890123456789',
  challenge: 'challenge-0123456789012345678901234567890123456789',
};

export interface AuthPartsHarness {
  readonly parts: AuthClientParts;
  readonly wire: ScriptedFetch;
  readonly storage: MemoryStorage;
  readonly navigations: string[];
}

export function authPartsHarness(replies: readonly ScriptedReply[]): AuthPartsHarness {
  const wire = scriptedFetch(replies);
  const storage = memoryStorage();
  const navigations: string[] = [];
  return {
    wire,
    storage,
    navigations,
    parts: {
      storage,
      fetch: wire.fetch,
      createPkcePair: () => Promise.resolve(FIXED_PKCE),
      navigate: (url) => {
        navigations.push(url);
      },
    },
  };
}
