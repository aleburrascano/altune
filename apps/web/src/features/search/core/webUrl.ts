const WEB_PROTOCOLS: readonly string[] = ['https:', 'http:'];

export function webUrlOrNull(text: string | null): string | null {
  if (text === null || !URL.canParse(text)) return null;
  return WEB_PROTOCOLS.includes(new URL(text).protocol) ? text : null;
}
