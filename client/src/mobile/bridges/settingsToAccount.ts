import { useAccountEmail, useSignOutAction } from '@features/account';
import type { SettingsAccount } from '@features/settings';

export function useSettingsAccount(): SettingsAccount {
  return { email: useAccountEmail(), signOut: useSignOutAction() };
}
