import type { AuthSource } from '@shared/auth';
import { warn } from '@shared/log';

async function revokeOnce(source: AuthSource): Promise<boolean> {
  try {
    const { error } = await source.signOutOtherSessions();
    if (error !== null) warn('[account] ending the other sessions was refused', error);
    return error === null;
  } catch (error) {
    warn('[account] ending the other sessions threw', error);
    return false;
  }
}

export async function revokeOtherSessions(source: AuthSource): Promise<boolean> {
  return (await revokeOnce(source)) || (await revokeOnce(source));
}
