import { readFileSync } from 'node:fs';
import { join } from 'node:path';

export const OPENAPI = 'apps/api/openapi.json';

export function responseFields(root) {
  const spec = JSON.parse(readFileSync(join(root, OPENAPI), 'utf8'));
  const schemas = spec.components?.schemas ?? {};
  const reached = new Set();

  const resolve = (ref) =>
    ref
      .replace(/^#\//, '')
      .split('/')
      .reduce((node, key) => node?.[key], spec);

  const visit = (node) => {
    if (node === null || typeof node !== 'object') return;
    if (typeof node.$ref === 'string') {
      const name = node.$ref.split('/').pop();
      if (node.$ref.startsWith('#/components/schemas/')) {
        if (reached.has(name)) return;
        reached.add(name);
      }
      visit(resolve(node.$ref));
      return;
    }
    for (const value of Object.values(node)) visit(value);
  };

  for (const operations of Object.values(spec.paths ?? {})) {
    for (const operation of Object.values(operations)) visit(operation.responses);
  }

  const fields = new Map();
  for (const name of [...reached].sort()) {
    const schema = schemas[name];
    const properties = { ...schema?.properties };
    for (const member of schema?.allOf ?? []) Object.assign(properties, member.properties);
    for (const [field, definition] of Object.entries(properties)) {
      const target = definition.$ref ? schemas[definition.$ref.split('/').pop()] : undefined;
      fields.set(`${name}.${field}`, {
        schema: name,
        field,
        definition,
        target,
        optional: !(schema.required ?? []).includes(field),
      });
    }
  }
  return fields;
}

export function schemaProps(fields) {
  const bySchema = new Map();
  for (const { schema, field } of fields.values()) {
    if (!bySchema.has(schema)) bySchema.set(schema, new Set());
    bySchema.get(schema).add(field);
  }
  return bySchema;
}
