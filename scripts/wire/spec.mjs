import { readFileSync } from 'node:fs';
import { join } from 'node:path';

export const OPENAPI = 'apps/api/openapi.json';
const METHODS = ['get', 'put', 'post', 'delete', 'patch'];

export function readSpec(root) {
  const spec = JSON.parse(readFileSync(join(root, OPENAPI), 'utf8'));
  const resolve = (ref) =>
    ref
      .replace(/^#\//, '')
      .split('/')
      .reduce((node, key) => node?.[key], spec);

  const reachedFrom = (node, reached = new Set()) => {
    if (node === null || typeof node !== 'object') return reached;
    if (typeof node.$ref === 'string') {
      const name = node.$ref.split('/').pop();
      if (node.$ref.startsWith('#/components/schemas/')) {
        if (reached.has(name)) return reached;
        reached.add(name);
      }
      return reachedFrom(resolve(node.$ref), reached);
    }
    for (const value of Object.values(node)) reachedFrom(value, reached);
    return reached;
  };

  const routes = new Map();
  for (const [path, item] of Object.entries(spec.paths ?? {})) {
    for (const method of METHODS) {
      if (item[method]) {
        routes.set(`${method.toUpperCase()} ${path}`, reachedFrom(item[method].responses));
      }
    }
  }
  return { spec, routes };
}

export function responseFields({ spec, routes }) {
  const schemas = spec.components?.schemas ?? {};
  const reached = new Set([...routes.values()].flatMap((names) => [...names]));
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
