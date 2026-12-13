import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

const GENERATED = 'apps/api/overseer/internal/adapters/goapi/wire.generated.go';
const SOURCE_ROOT = 'apps/api/overseer';
const SKIPPED_DIR = /^(testdata|node_modules|vendor)$/;
const STRUCT = /^type (\w+) struct \{/;
const FIELD = /^\s+(\w+)\s+\S.*`json:"([^",]+)[^"]*"`/;
const MEMBER = /\.(\w+)\b(?!\s*=[^=])/g;

export function goNames(root) {
  const names = new Map();
  let schema;
  const text = readFileSync(join(root, GENERATED), 'utf8');
  for (const line of text.split('\n')) {
    const struct = STRUCT.exec(line);
    if (struct) schema = struct[1];
    else if (line.startsWith('}')) schema = undefined;
    else if (schema) {
      const field = FIELD.exec(line);
      if (field) names.set(`${schema}.${field[2]}`, field[1]);
    }
  }
  if (names.size === 0 && text.trim() !== '') {
    throw new Error(
      `${GENERATED} has no struct fields with a json tag the reader knows; the generator's format changed`,
    );
  }
  return names;
}

function goSources(root, dir, out = []) {
  for (const entry of readdirSync(join(root, dir), { withFileTypes: true })) {
    if (entry.isDirectory()) {
      if (!SKIPPED_DIR.test(entry.name)) goSources(root, join(dir, entry.name), out);
    } else if (
      entry.name.endsWith('.go') &&
      !entry.name.endsWith('_test.go') &&
      !entry.name.endsWith('.generated.go')
    ) {
      out.push(join(dir, entry.name));
    }
  }
  return out;
}

export function overseerStatuses(root, schemaProps) {
  const generated = goNames(root);
  const members = new Set();
  for (const file of goSources(root, SOURCE_ROOT)) {
    const text = readFileSync(join(root, file), 'utf8').replaceAll(/\/\/.*$/gm, '');
    for (const match of text.matchAll(MEMBER)) members.add(match[1]);
  }
  const status = new Map();
  for (const [schema, props] of schemaProps) {
    for (const field of props) {
      const key = `${schema}.${field}`;
      const name = generated.get(key);
      status.set(key, name !== undefined && members.has(name) ? 'used' : 'unused');
    }
  }
  return { status };
}
