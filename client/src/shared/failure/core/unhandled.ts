const DISCRIMINANT_FIELDS = ['kind', 'type'] as const;

function describeUnhandled(value: unknown): string {
  if (typeof value === 'object' && value !== null) {
    for (const field of DISCRIMINANT_FIELDS) {
      const discriminant: unknown = field in value ? Reflect.get(value, field) : undefined;
      if (typeof discriminant === 'string') return `of ${field} ${JSON.stringify(discriminant)}`;
    }
  }
  return `of typeof ${typeof value}`;
}

export function unhandled(value: never): never {
  throw new Error(`unhandled value ${describeUnhandled(value)}`);
}
