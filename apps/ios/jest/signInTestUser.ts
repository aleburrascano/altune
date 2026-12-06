import * as SecureStore from 'expo-secure-store';
import { secureStoreDouble } from '@testing/fakes/secureStoreDouble';

const SESSION_SECONDS = 3600;
const MS_PER_SECOND = 1000;
const STORAGE_KEY = 'altune-auth-session-fixture';

function testUserSession(): string {
  return JSON.stringify({
    access_token: 'tok',
    refresh_token: 'refresh',
    token_type: 'bearer',
    expires_in: SESSION_SECONDS,
    expires_at: Math.floor(Date.now() / MS_PER_SECOND) + SESSION_SECONDS,
    user: { id: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa', aud: 'authenticated' },
  });
}

export function seedTestUserSession(): void {
  secureStoreDouble.seed(STORAGE_KEY, testUserSession());
}

export async function signInTestUser(): Promise<void> {
  await SecureStore.setItemAsync(STORAGE_KEY, testUserSession());
}
