import { systemRandom } from '@shared/id';
import { createTransientRetryOptions } from '@shared/query';

export const transientRetryOptions = createTransientRetryOptions({ random: systemRandom });
