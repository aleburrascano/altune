import { warn } from '@shared/log';

export function browserStorage(): Storage | undefined {
  if (!('window' in globalThis)) return undefined;
  try {
    return globalThis.window.localStorage;
  } catch (error) {
    warn('[files] browser storage is unavailable', error);
    return undefined;
  }
}
