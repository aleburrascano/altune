export function isPrerender(): boolean {
  return typeof window === 'undefined';
}
