export function cookieOrigin(): string | undefined {
  if (__DEV__ || typeof window === 'undefined') return undefined;
  return window.location.origin;
}
