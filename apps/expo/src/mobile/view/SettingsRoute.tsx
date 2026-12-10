import type { ReactElement } from 'react';

import { systemRandom } from '@shared/id';
import { createTransientRetryOptions } from '@shared/query';
import { SettingsScreen } from '@features/settings';

import { useSettingsAccount } from '@/mobile/bridges/accountFromSettings';

const retryOptions = createTransientRetryOptions({ random: systemRandom });

export function SettingsRoute(): ReactElement {
  return <SettingsScreen retryOptions={retryOptions} account={useSettingsAccount()} />;
}
