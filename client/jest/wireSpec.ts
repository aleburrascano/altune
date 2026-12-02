import * as fs from 'fs';
import * as path from 'path';

type Json = Record<string, unknown>;

const SPEC_PATH = path.join(__dirname, '..', '..', 'services', 'go-api', 'openapi.json');

const spec = JSON.parse(fs.readFileSync(SPEC_PATH, 'utf8')) as Json;

function member(value: unknown, key: string, where: string): unknown {
  if (typeof value !== 'object' || value === null || !(key in value)) {
    throw new Error(`openapi.json has no ${where}`);
  }
  return (value as Json)[key];
}

export function schemaEnum(name: string): string[] {
  const list = member(
    member(member(spec, 'components', 'components'), 'schemas', 'schemas'),
    name,
    name,
  );
  const values = member(list, 'enum', `${name}.enum`);
  return values as string[];
}

export function queryParameterSchema(route: string, name: string): Json {
  const parameters = member(
    member(member(member(spec, 'paths', 'paths'), route, route), 'get', `GET ${route}`),
    'parameters',
    `parameters of GET ${route}`,
  ) as { name: string; in: string; schema: Json }[];
  const found = parameters.find((parameter) => parameter.in === 'query' && parameter.name === name);
  if (!found) throw new Error(`openapi.json has no query parameter ${name} on GET ${route}`);
  return found.schema;
}

export function schemaPropertyTypes(name: string): Record<string, string[]> {
  const schema = member(
    member(member(spec, 'components', 'components'), 'schemas', 'schemas'),
    name,
    name,
  );
  const properties = member(schema, 'properties', `${name}.properties`) as Record<
    string,
    { type: string }
  >;
  return Object.fromEntries(Object.entries(properties).map(([key, prop]) => [key, [prop.type]]));
}
