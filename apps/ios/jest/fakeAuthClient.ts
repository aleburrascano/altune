import type { AuthClient } from '@shared/auth';
import { partialOf } from './typedDoubles';

type Auth = AuthClient['auth'];

export type LooseAuth = { [K in keyof Auth]?: unknown };

export function authClientOver(auth: LooseAuth): AuthClient {
  return {
    auth: partialOf<Auth>(auth),
    clearPersistedSession: () => Promise.resolve(),
    isRenewing: () => false,
  };
}
