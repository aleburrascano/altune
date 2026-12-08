export type Landing = 'callback' | 'confirm' | 'recovery';

export const AUTH_LANDING_PATH: Readonly<Record<Landing, string>> = {
  callback: '/auth/callback',
  confirm: '/auth/confirm',
  recovery: '/auth/recovery',
};

export function landingUrl(origin: string, landing: Landing): string {
  return `${origin}${AUTH_LANDING_PATH[landing]}`;
}
