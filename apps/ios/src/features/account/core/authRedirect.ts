import { webOrigin, type Device } from '@shared/device';
import { schemePrefix } from '@features/account/core/appScheme';
import { isPresent } from '@features/account/core/isPresent';

export interface AuthLinkHost {
  scheme: string;
  origin: string | null;
}

export function appLinkHost({
  declaredAppScheme,
}: Pick<Device, 'declaredAppScheme'>): AuthLinkHost {
  return { scheme: schemePrefix(declaredAppScheme()), origin: webOrigin() };
}

export const LINK_PATH = {
  recovery: 'auth/recovery',
  confirm: 'auth/confirm',
  oauth: 'auth/callback',
} as const;

export type AuthRedirectIntent = 'callback' | 'confirm' | 'recovery';

const REDIRECT_PATH_FOR_INTENT: Record<AuthRedirectIntent, string> = {
  callback: LINK_PATH.oauth,
  confirm: LINK_PATH.confirm,
  recovery: LINK_PATH.recovery,
};

export function authRedirectUrl(intent: AuthRedirectIntent, host: AuthLinkHost): string {
  const path = REDIRECT_PATH_FOR_INTENT[intent];
  return isPresent(host.origin) ? `${host.origin}/${path}` : `${host.scheme}${path}`;
}
