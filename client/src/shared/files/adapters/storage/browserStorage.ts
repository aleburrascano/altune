import { warn } from '@shared/log';

export function browserStorage(): Storage | undefined {
  const browser = (globalThis as { window?: Window }).window;
  if (browser === undefined) return undefined;
  try {
    return browser.localStorage;
  } catch (error) {
    warn('[files] browser storage is unavailable', error);
    return undefined;
  }
}
