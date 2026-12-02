export function browserStorage(): Storage | undefined {
  const browser = (globalThis as { window?: Window }).window;
  if (browser === undefined) return undefined;
  try {
    return browser.localStorage;
  } catch {
    return undefined;
  }
}
