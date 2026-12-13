export function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null;
}

export function textField(source: Record<string, unknown>, name: string): string | undefined {
  const value = source[name];
  return typeof value === 'string' && value !== '' ? value : undefined;
}

const NO_TEXTS: readonly string[] = Object.freeze([]);

function textsField(source: Record<string, unknown>, name: string): readonly string[] {
  const value = source[name];
  if (!Array.isArray(value)) return NO_TEXTS;
  return value.filter((item): item is string => typeof item === 'string' && item !== '');
}

export function weakReasonsOf(body: Record<string, unknown>): readonly string[] {
  const weak = recordField(body, 'weak_password');
  return weak === undefined ? NO_TEXTS : textsField(weak, 'reasons');
}

export function recordField(
  source: Record<string, unknown>,
  name: string,
): Record<string, unknown> | undefined {
  const value = source[name];
  return isRecord(value) ? value : undefined;
}

export function numberField(source: Record<string, unknown>, name: string): number | undefined {
  const value = source[name];
  return typeof value === 'number' ? value : undefined;
}
