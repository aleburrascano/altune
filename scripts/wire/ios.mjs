import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import {
  aliasPattern,
  operationBodies,
  readsOf,
  schemaMembers,
  schemaVariants,
} from './swiftflow.mjs';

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

function decoderReads(texts, readers, schemaProps) {
  const reads = new Set();
  for (const [typeName, schema] of Object.entries(readers)) {
    if (!schemaProps.has(schema)) {
      throw new Error(`spec/wire/readers.json: ios reader ${typeName} names no schema ${schema}`);
    }
    const declaration = new RegExp(`\\bstruct\\s+${typeName}\\b[^{]*\\{`);
    const text = texts.find((candidate) => declaration.test(candidate));
    if (!text) {
      throw new Error(`spec/wire/readers.json: apps/ios declares no struct ${typeName}`);
    }
    const start = text.search(declaration) + text.match(declaration)[0].length;
    let depth = 1;
    let end = start;
    while (end < text.length && depth > 0) {
      if (text[end] === '{') depth += 1;
      else if (text[end] === '}') depth -= 1;
      end += 1;
    }
    const body = text.slice(start, end);
    const outside = text.slice(0, start) + text.slice(start + body.length);
    for (const member of body.matchAll(/\b(?:let|var)\s+(\w+)\s*:/g)) {
      if (new RegExp(`\\.${member[1]}\\b`).test(outside)) reads.add(`${schema}.${member[1]}`);
    }
  }
  return reads;
}

export function iosStatuses(root, schemaProps, readers = {}) {
  const generated = swiftNames(root);
  const texts = SOURCE_ROOTS.flatMap((source) => swiftSources(root, source)).map((file) =>
    readFileSync(join(root, file), 'utf8').replaceAll(/\/\/.*$/gm, ''),
  );
  const bodies = operationBodies(root);
  const model = {
    members: schemaMembers(root),
    variants: schemaVariants(root),
    alias: aliasPattern(texts),
    bodies,
    operations: new Set([...bodies.keys()].map((key) => key.split('.')[0])),
  };
  const reads = decoderReads(texts, readers, schemaProps);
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
