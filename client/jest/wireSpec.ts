import * as fs from 'fs';
import * as path from 'path';

type Json = Record<string, unknown>;

const SPEC_PATH = path.join(__dirname, '..', '..', 'services', 'go-api', 'openapi.json');

const spec: unknown = JSON.parse(fs.readFileSync(SPEC_PATH, 'utf8'));

function isJson(value: unknown): value is Json {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function member(value: unknown, key: string, where: string): unknown {
  if (typeof value !== 'object' || value === null || !(key in value)) {
    throw new Error(`openapi.json has no ${where}`);
  }
  return Reflect.get(value, key);
}

export function schemaEnum(name: string): string[] {
  const list = member(
    member(member(spec, 'components', 'components'), 'schemas', 'schemas'),
    name,
    name,
  );
  const values = member(list, 'enum', `${name}.enum`);
  if (!Array.isArray(values)) throw new Error(`openapi.json ${name}.enum is not a list`);
  return values.map((value) => {
    if (typeof value !== 'string') throw new Error(`openapi.json ${name}.enum has a non-string`);
    return value;
  });
}

export function queryParameterSchema(route: string, name: string): Json {
  const parameters = member(
    member(member(member(spec, 'paths', 'paths'), route, route), 'get', `GET ${route}`),
    'parameters',
    `parameters of GET ${route}`,
  );
  if (!Array.isArray(parameters)) throw new Error(`openapi.json parameters of GET ${route}`);
  const found: unknown = parameters.find(
    (parameter: unknown) =>
      isJson(parameter) && parameter['in'] === 'query' && parameter['name'] === name,
  );
  const schema = member(found, 'schema', `schema of query parameter ${name} on GET ${route}`);
  if (!isJson(schema)) throw new Error(`openapi.json schema of ${name} is not an object`);
  return schema;
}

export function schemaPropertyTypes(name: string): Record<string, string[]> {
  const schema = member(
    member(member(spec, 'components', 'components'), 'schemas', 'schemas'),
    name,
    name,
  );
  const properties = member(schema, 'properties', `${name}.properties`);
  if (typeof properties !== 'object' || properties === null) {
    throw new Error(`openapi.json ${name}.properties is not an object`);
  }
  return Object.fromEntries(
    Object.entries(properties).map(([key, prop]): [string, string[]] => [
      key,
      [String(isJson(prop) ? prop['type'] : undefined)],
    ]),
  );
}
