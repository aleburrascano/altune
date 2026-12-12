import type { OAuthJourneyStore, PendingOAuth } from '@features/account/ports/oauthJourneyStore';
import type { AuthStorage } from '@shared/auth';
import { warn } from '@shared/log';

const KEY = 'altune-oauth-journey';
const MAX_AGE_MS = 1_800_000;

function isPending(value: unknown): value is PendingOAuth {
  return (
    typeof value === 'object' &&
    value !== null &&
    'correlationId' in value &&
    typeof value.correlationId === 'string' &&
    'startedAtWallMs' in value &&
    typeof value.startedAtWallMs === 'number'
  );
}

export function createOAuthJourneyStore(
  storage: AuthStorage,
  now: () => number,
): OAuthJourneyStore {
  return {
    async save(pending) {
      try {
        await storage.setItem(KEY, JSON.stringify(pending));
      } catch (error) {
        warn('[account] the Google journey could not be kept across the redirect', error);
      }
    },
    async take() {
      try {
        const raw = await storage.getItem(KEY);
        await storage.removeItem(KEY);
        if (raw === null) return null;
        const value: unknown = JSON.parse(raw);
        if (!isPending(value)) return null;
        return now() - value.startedAtWallMs <= MAX_AGE_MS ? value : null;
      } catch (error) {
        warn('[account] the Google journey could not be read back', error);
        return null;
      }
    },
  };
}
