import { createAppAuth, createSessionExpiry, type AppAuth } from '@shared/auth';
import { warn } from '@shared/log';
import { createDetailHandoffs } from '@shared/navigation';
import { createSessionLifecycle } from '@shared/session';
import type { ApiAuth } from '@shared/apiClient';
import { appLikeAuthClient } from '@testing/appAuthClient.js';
import { authClientOver, type LooseAuth } from '@testing/fakeAuthClient';

export const testLifecycle = createSessionLifecycle({ warn });

export const testDetailHandoffs = createDetailHandoffs({ onSignOut: testLifecycle.onSignOut });

export const readDetailHandoff = testDetailHandoffs.read;

export const detailHref = testDetailHandoffs.href;

export const testExpiry = createSessionExpiry(testLifecycle);

export const testAppAuth = createAppAuth(appLikeAuthClient());

let sessionLookupOverride: AppAuth['auth'] | null = null;

export const testApiAuth: ApiAuth = {
  getSession: () => (sessionLookupOverride ?? testAppAuth.auth).getSession(),
};

export function replaceTestSessionLookup(loose: LooseAuth): void {
  sessionLookupOverride = authClientOver(loose).auth;
}

export function routeTestApiThrough(auth: AppAuth['auth']): void {
  sessionLookupOverride = auth;
}

export function restoreTestSessionLookup(): void {
  sessionLookupOverride = null;
}

export const { notifyIdentityChange, onIdentityChange, onSignOut, runSignOutCleanups } =
  testLifecycle;

export const {
  clearSessionExpired,
  getSessionExpired,
  markSessionExpired,
  renewSessionCredentials,
} = testExpiry;
