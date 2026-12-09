export function withKeys<T>(items: T[], identity: (item: T) => string): { item: T; key: string }[] {
  const seen = new Map<string, number>();
  return items.map((item) => {
    const base = identity(item);
    const repeat = seen.get(base) ?? 0;
    seen.set(base, repeat + 1);
    return { item, key: `${base}#${repeat}` };
  });
}
