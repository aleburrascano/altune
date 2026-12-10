export function schemePrefix(declared: string | readonly string[] | undefined): string {
  const primary = typeof declared === 'object' ? declared[0] : declared;
  if (typeof primary !== 'string' || primary === '') {
    throw new Error('Missing required Expo config field `scheme` (apps/expo/app.json)');
  }
  return `${primary.toLowerCase()}://`;
}
