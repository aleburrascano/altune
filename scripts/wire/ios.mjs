import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { aliasPattern, operationBodies, readsOf, schemaMembers } from './swiftflow.mjs';

const GENERATED_SCHEMAS =
  'apps/ios/AltuneKit/Sources/AltuneAPI/Generated/Types+Components+Schemas.swift';
const SOURCE_ROOTS = ['apps/ios/Altune', 'apps/ios/AltuneKit/Sources'];
const SKIPPED_DIR = /^(Generated|\.build|node_modules|Tests|AltuneTests|AltuneUITests)$/;
const STRUCT = /^ {8}public struct (\w+)\b/;
const KEY_CASE = /^ {16}case (\w+)(?: = "([^"]+)")?\s*$/;

export function swiftNames(root) {
  const text = readFileSync(join(root, GENERATED_SCHEMAS), 'utf8');
  const lines = text.split('\n');
  const names = new Map();
  let schema;
  let inKeys = false;
  for (const line of lines) {
    const struct = STRUCT.exec(line);
    if (struct) schema = struct[1];
    else if (/^ {12}public enum CodingKeys\b/.test(line)) inKeys = true;
    else if (inKeys && /^ {12}\}/.test(line)) inKeys = false;
    else if (inKeys && schema) {
      const key = KEY_CASE.exec(line);
      if (key) names.set(`${schema}.${key[2] ?? key[1]}`, key[1]);
    }
  }
  if (names.size === 0 && text.trim() !== '') {
    throw new Error(
      `${GENERATED_SCHEMAS} has no CodingKeys table the reader knows (a struct at 8 spaces, its cases at 16); the generator's format changed`,
    );
  }
  return names;
}

export function camelCase(snake) {
  return snake.replace(/_(\w)/g, (_, letter) => letter.toUpperCase());
}

function swiftSources(root, dir, out = []) {
  for (const entry of readdirSync(join(root, dir), { withFileTypes: true })) {
    if (entry.isDirectory()) {
      if (!SKIPPED_DIR.test(entry.name)) swiftSources(root, join(dir, entry.name), out);
    } else if (entry.name.endsWith('.swift')) out.push(join(dir, entry.name));
  }
  return out;
}

export function iosStatuses(root, schemaProps) {
  const generated = swiftNames(root);
  const texts = SOURCE_ROOTS.flatMap((source) => swiftSources(root, source)).map((file) =>
    readFileSync(join(root, file), 'utf8').replaceAll(/\/\/.*$/gm, ''),
  );
  const bodies = operationBodies(root);
  const model = {
    members: schemaMembers(root),
    alias: aliasPattern(texts),
    bodies,
    operations: new Set([...bodies.keys()].map((key) => key.split('.')[0])),
  };
  const reads = new Set();
  for (const text of texts) for (const read of readsOf(text, model)) reads.add(read);
  const status = new Map();
  for (const [schema, props] of schemaProps) {
    for (const field of props) {
      const key = `${schema}.${field}`;
      const name = generated.get(key) ?? camelCase(field);
      status.set(key, reads.has(`${schema}.${name}`) ? 'used' : 'unused');
    }
  }
  return { status };
}
