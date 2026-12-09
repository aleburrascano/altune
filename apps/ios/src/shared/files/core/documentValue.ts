export type DocumentValue =
  | string
  | number
  | boolean
  | null
  | DocumentValue[]
  | { [key: string]: DocumentValue };

export function documentValueOf(raw: unknown): DocumentValue {
  if (raw === null || typeof raw === 'string' || typeof raw === 'number') return raw;
  if (typeof raw === 'boolean') return raw;
  if (Array.isArray(raw)) return raw.map(documentValueOf);
  if (typeof raw === 'object') {
    return Object.fromEntries(
      Object.keys(raw).map((key) => [key, documentValueOf(Reflect.get(raw, key))]),
    );
  }
  throw new TypeError(`not a JSON value: ${typeof raw}`);
}
