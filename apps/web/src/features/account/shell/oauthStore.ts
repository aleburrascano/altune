import { createOAuthJourneyStore } from '@features/account/adapters/storage/oauthJourneyStore';
import type { OAuthJourneyStore } from '@features/account/ports/oauthJourneyStore';
import { createAuthStorage } from '@shared/auth';
import { wallNow } from '@shared/timing';

export function appOAuthJourneyStore(): OAuthJourneyStore {
  return createOAuthJourneyStore(createAuthStorage(), wallNow);
}
