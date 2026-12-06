import { warn } from '@shared/log';

export type EmptyKeyReporter = (field: string) => void;

export function emptyKeyReporter(): EmptyKeyReporter {
  let count = 0;
  return (field) => {
    count += 1;
    warn('[api] ignored an empty favorite key', { field, count });
  };
}
