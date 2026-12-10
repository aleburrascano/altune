import type { SessionLifecycle } from '@shared/session';
import { warn } from '@shared/log';

import type { AuthSource } from '@shared/auth/ports/authSource';

export async function primeSignedInUser(
  source: Pick<AuthSource, 'getSession'>,
  session: Pick<SessionLifecycle, 'primeSignedInState'>,
): Promise<void> {
  try {
    const { data: sessionData } = await source.getSession();
    session.primeSignedInState(sessionData.session ? 'signed-in' : 'signed-out');
  } catch (error) {
    warn('[auth] headless sign-in prime failed', error);
  }
}
