import type { ReactElement } from 'react';

import { SettingsScreen } from '@features/settings';
import type { RetryOptions } from '@features/settings/core/retryOptions';

import { useSettingsAccount } from '@/mobile/bridges/accountFromSettings';

interface SettingsScreenWithAccountProps {
  retryOptions: RetryOptions;
}

export function SettingsScreenWithAccount({
  retryOptions,
}: SettingsScreenWithAccountProps): ReactElement {
  return <SettingsScreen retryOptions={retryOptions} account={useSettingsAccount()} />;
}
