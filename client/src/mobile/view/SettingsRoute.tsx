import type { ReactElement } from 'react';

import { systemRandom } from '@shared/id';
import { createTransientRetryOptions } from '@shared/query';
import { SettingsScreen } from '@features/settings';

const retryOptions = createTransientRetryOptions({ random: systemRandom });

export function SettingsRoute(): ReactElement {
  return <SettingsScreen retryOptions={retryOptions} />;
}
