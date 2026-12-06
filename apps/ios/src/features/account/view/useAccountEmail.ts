import { useSession } from '@shared/auth';
import { accountEmail } from '@features/account/core/accountEmail';

export function useAccountEmail(): string {
  return accountEmail(useSession());
}
