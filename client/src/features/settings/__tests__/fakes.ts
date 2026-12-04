import type { ClearHistoryMutation } from '@features/settings/ports/ports';
import type { SettingsAccount } from '@features/settings/view/SettingsProvider';

export function idleClearHistory(): ReturnType<ClearHistoryMutation> {
  return {
    action: 'settings.clear_search_history',
    mutationFn: () => Promise.resolve(),
  };
}

export const idleAccount: SettingsAccount = {
  email: 'me@example.com',
  signOut: {
    key: 'sign-out',
    row: { testID: 'settings-sign-out', label: 'Sign out' },
    confirm: {
      testID: 'settings-confirm-sign-out',
      title: 'Sign out?',
      body: 'Ends the session.',
      confirmLabel: 'Sign out',
      onConfirm: () => undefined,
    },
    icon: () => null,
  },
};
