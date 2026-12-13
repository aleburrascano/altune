import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

const GENERATED = 'apps/ios/AltuneKit/Sources/AltuneAPI/Generated';
const SCHEMAS_FILE = `${GENERATED}/Types+Components+Schemas.swift`;
const OPERATIONS_FILE = `${GENERATED}/Types+Operations.swift`;
const ALIAS = /\btypealias\s+(\w+)\s*=\s*Components\.Schemas\b(?!\.)/g;
const ITERATORS = new Set([
  'map',
  'compactMap',
  'flatMap',
  'filter',
  'forEach',
  'first',
  'contains',
  'allSatisfy',
  'sorted',
  'min',
  'max',
]);
const SAME_ELEMENT = new Set(['first', 'last', 'min', 'max']);
const WORD = /(?<![\w$.])\$?\w+/g;
const BODY_OPEN = /^(?:(?!\n\s*(?:func|init|var|let|case)\b)[^{])*\{/;
const FUNC_OPEN = /\s*\w+\s*(?:<[^>]*>)?\s*\(/y;
const INIT_OPEN = /[?!]?\s*(?:<[^>]*>)?\s*\(/y;
const MEMBER = /\s*[?!]?\s*\.(\w+)/y;
const CALL = /\s*\(/y;
const DEFAULTED = /\s*\?\?\s*(?:\[\]|nil)\s*\)/y;
const SUBSCRIPT = /\s*\[/y;
const BINDING = /\s+(\w+)(?:\s*:\s*([^=\n{,]+))?\s*(=\s*)?/y;
const VARIANT = /\s*\.(\w+)\(\s*let\s+(\w+)\s*\)/y;
const EACH = /\s+(\w+)\s+in\s+/y;
const TRAILING = /\s*(?=\{)/y;
const CLOSURE_HEAD = /^\{\s*(?:\[[^\]]*\]\s*)?(?:(\w+)(?:\s*,\s*\w+)*\s+in\b)?/;
const EFFECTS = /^(?:try[?!]?\s+|await\s+)+/;
const ASSIGNED = /^\s*=(?!=)/;

export function schemaMembers(root) {
  const text = readFileSync(join(root, SCHEMAS_FILE), 'utf8');
  const members = new Map();
  let schema;
  for (const line of text.split('\n')) {
    const struct = /^ {8}public struct (\w+)\b/.exec(line);
    if (struct) {
      schema = struct[1];
      members.set(schema, new Map());
      continue;
    }
    const property = /^ {12}public var (\w+): (.+)$/.exec(line);
    if (property && schema) {
      const type = parseType(property[2], /^Components\.Schemas$/);
      if (type) members.get(schema).set(property[1], type);
    }
  }
  return members;
}

export function schemaVariants(root) {
  const text = readFileSync(join(root, SCHEMAS_FILE), 'utf8');
  const variants = new Map();
  let inUnion = false;
  for (const line of text.split('\n')) {
    if (/^ {8}(?:@frozen )?public (?:enum|struct) /.test(line))
      inUnion = /^ {8}@frozen public enum /.test(line);
    const variant = inUnion && /^ {12}case (\w+)\(Components\.Schemas\.(\w+)\)\s*$/.exec(line);
    if (!variant) continue;
    const known = variants.get(variant[1]);
    variants.set(variant[1], known === undefined || known === variant[2] ? variant[2] : null);
  }
  for (const [name, schema] of variants) if (schema === null) variants.delete(name);
  return variants;
}

export function operationBodies(root) {
  const path = join(root, OPERATIONS_FILE);
  const bodies = new Map();
  if (!existsSync(path)) return bodies;
  let operation;
  let section;
  let status;
  for (const line of readFileSync(path, 'utf8').split('\n')) {
    const top = /^ {4}public enum (\w+)\b/.exec(line);
    const part = /^ {8}(?:@frozen )?public (?:enum|struct) (\w+)\b/.exec(line);
    const response = /^ {12}public struct (\w+)\b/.exec(line);
    const json = /^ +case json\(Components\.Schemas\.(\w+)\)/.exec(line);
    if (top) operation = top[1];
    else if (part) section = part[1];
    else if (response) status = response[1];
    else if (json && operation && section === 'Output' && status) {
      bodies.set(`${lowerFirst(operation)}.${lowerFirst(status)}`, json[1]);
    }
  }
  return bodies;
}

export function aliasPattern(texts) {
  const names = new Set(['Components.Schemas']);
  for (const text of texts) {
    for (const match of text.matchAll(ALIAS)) names.add(match[1]);
  }
  return new RegExp(`^(?:${[...names].map((name) => name.replaceAll('.', '\\.')).join('|')})$`);
}

export function readsOf(text, model) {
  const reads = new Set();
  const env = new Map();
  WORD.lastIndex = 0;
  let scopeEnd = Number.POSITIVE_INFINITY;
  for (let found = WORD.exec(text); found; found = WORD.exec(text)) {
    const word = found[0];
    const after = found.index + word.length;
    if (found.index >= scopeEnd) {
      env.clear();
      scopeEnd = Number.POSITIVE_INFINITY;
    }
    if (word === 'func' || word === 'init') {
      scopeEnd = signature(text, after, word, env, model) ?? scopeEnd;
    } else if (word === 'let' || word === 'var') bind(text, after, env, model, reads);
    else if (word === 'for') each(text, after, env, model, reads);
    else if (word === 'case') variant(text, after, env, model);
    else chain(text, found.index, env, model, reads);
    WORD.lastIndex = after;
  }
  return reads;
}

function signature(text, from, word, env, model) {
  const open = word === 'func' ? FUNC_OPEN : INIT_OPEN;
  open.lastIndex = from;
  const found = open.exec(text);
  if (!found) return;
  env.clear();
  const params = balanced(text, open.lastIndex - 1, '(', ')');
  if (params === undefined) return;
  for (const param of splitTop(params)) {
    const parts = /^\s*(?:(\w+)\s+)?(\w+)\s*:\s*([^=]+?)\s*(?:=.*)?$/s.exec(param);
    if (parts) setOrDrop(env, parts[2], parseType(parts[3], model.alias));
  }
  const after = open.lastIndex + params.length + 1;
  const brace = BODY_OPEN.exec(text.slice(after, after + 400));
  if (!brace) return undefined;
  const start = after + brace[0].length - 1;
  const body = balanced(text, start, '{', '}');
  return body === undefined ? undefined : start + body.length + 2;
}

function bind(text, from, env, model, reads) {
  BINDING.lastIndex = from;
  const match = BINDING.exec(text);
  if (!match) return;
  const [, name, annotation, assign] = match;
  const declared = annotation ? parseType(annotation, model.alias) : undefined;
  if (declared) return env.set(name, declared);
  if (!assign) return annotation ? env.delete(name) : undefined;
  const start = skipEffects(text, BINDING.lastIndex);
  setOrDrop(env, name, chain(text, start, env, model, reads));
}

function each(text, from, env, model, reads) {
  EACH.lastIndex = from;
  const match = EACH.exec(text);
  if (!match) return;
  const value = chain(text, skipEffects(text, EACH.lastIndex), env, model, reads);
  setOrDrop(env, match[1], value?.schema ? { schema: value.schema } : undefined);
}

function variant(text, from, env, model) {
  VARIANT.lastIndex = from;
  const match = VARIANT.exec(text);
  if (!match) return;
  const schema = model.members.has(match[1]) ? match[1] : model.variants?.get(match[1]);
  if (schema && model.members.has(schema)) env.set(match[2], { schema });
}

function skipEffects(text, from) {
  const lead = EFFECTS.exec(text.slice(from, from + 24));
  return from + (lead ? lead[0].length : 0);
}

function setOrDrop(env, name, type) {
  if (type) env.set(name, type);
  else env.delete(name);
}

function chain(text, start, env, model, reads) {
  const head = /\$?\w+/y;
  head.lastIndex = start;
  const first = head.exec(text);
  if (!first) return undefined;
  let current = env.get(first[0]);
  let receiver;
  let last;
  let position = head.lastIndex;
  for (;;) {
    MEMBER.lastIndex = position;
    const member = MEMBER.exec(text);
    if (member) {
      receiver = current;
      last = member[1];
      position = MEMBER.lastIndex;
      current = step(current, last, model, reads, text.slice(position, position + 8));
      continue;
    }
    CALL.lastIndex = position;
    const call = CALL.exec(text);
    if (call) {
      const args = balanced(text, CALL.lastIndex - 1, '(', ')');
      if (args === undefined) break;
      position = CALL.lastIndex + args.length + 1;
      const element = elementOf(last, receiver);
      const keyPath = /^\s*\\\.([\w.]+)\s*$/.exec(args);
      if (keyPath && element) {
        keyPath[1].split('.').reduce((at, name) => step(at, name, model, reads, ''), element);
      }
      if (/^\s*\{/.test(args)) closure(args.trimStart(), element, env);
      current = afterCall(current);
      last = undefined;
      continue;
    }
    DEFAULTED.lastIndex = position;
    if (DEFAULTED.exec(text)) {
      position = DEFAULTED.lastIndex;
      continue;
    }
    SUBSCRIPT.lastIndex = position;
    if (!SUBSCRIPT.exec(text)) break;
    const inner = balanced(text, SUBSCRIPT.lastIndex - 1, '[', ']');
    if (inner === undefined) break;
    position = SUBSCRIPT.lastIndex + inner.length + 1;
  }
  TRAILING.lastIndex = position;
  if (TRAILING.exec(text)) {
    const element = elementOf(last, receiver);
    closure(text.slice(TRAILING.lastIndex, TRAILING.lastIndex + 80), element, env);
    if (!element && !current) return returned(text, TRAILING.lastIndex, env, model, reads);
  }
  return current;
}

function returned(text, open, env, model, reads) {
  const body = balanced(text, open, '{', '}');
  if (body === undefined) return undefined;
  const indent = body.length - body.trimStart().length;
  const type = chain(text, skipEffects(text, open + 1 + indent), env, model, reads);
  return type?.schema ? type : undefined;
}

function afterCall(current) {
  if (current?.result) return { schema: current.result };
  return current?.operation ? current : undefined;
}

function elementOf(method, receiver) {
  return ITERATORS.has(method) && receiver?.schema ? { schema: receiver.schema } : undefined;
}

function closure(text, element, env) {
  const parts = CLOSURE_HEAD.exec(text);
  if (!parts) return;
  setOrDrop(env, '$0', element);
  if (parts[1]) setOrDrop(env, parts[1], element);
}

function step(current, name, model, reads, following) {
  if (current?.schema) {
    if (!ASSIGNED.test(following)) reads.add(`${current.schema}.${name}`);
    const next = model.members.get(current.schema)?.get(name);
    if (next) return next;
    return SAME_ELEMENT.has(name) ? current : undefined;
  }
  if (current?.operation) {
    if (!current.response) return { operation: current.operation, response: name };
    if (name === 'body') return { ...current, body: true };
    const schema =
      name === 'json' && current.body
        ? model.bodies.get(`${current.operation}.${current.response}`)
        : undefined;
    return schema ? { schema } : undefined;
  }
  return !current && model.operations.has(name) ? { operation: name } : undefined;
}

function parseType(text, alias) {
  let rest = text.trim().replace(/^(?:@\w+\s+|inout\s+|any\s+|some\s+)+/, '');
  const fn = /^\(\s*\)\s*(?:async\s+)?(?:throws(?:\([^)]*\))?\s+)?->\s*(.+)$/s.exec(rest);
  if (fn) {
    const returned = parseType(fn[1], alias);
    return returned?.schema ? { result: returned.schema } : undefined;
  }
  rest = rest.replace(/[?!]$/, '');
  const list = /^\[(.+)\]$/.exec(rest);
  if (list) rest = list[1].replace(/[?!]$/, '');
  const dot = rest.lastIndexOf('.');
  if (dot < 0 || !/^\w+$/.test(rest.slice(dot + 1))) return undefined;
  return alias.test(rest.slice(0, dot)) ? { schema: rest.slice(dot + 1) } : undefined;
}

function balanced(text, open, left, right) {
  let depth = 0;
  for (let index = open; index < text.length; index += 1) {
    if (text[index] === left) depth += 1;
    else if (text[index] === right) {
      depth -= 1;
      if (depth === 0) return text.slice(open + 1, index);
    }
  }
  return undefined;
}

function splitTop(text) {
  const parts = [];
  let depth = 0;
  let from = 0;
  for (let index = 0; index < text.length; index += 1) {
    const char = text[index];
    if ('([<{'.includes(char)) depth += 1;
    else if (')]}'.includes(char) || (char === '>' && text[index - 1] !== '-')) depth -= 1;
    else if (char === ',' && depth === 0) {
      parts.push(text.slice(from, index));
      from = index + 1;
    }
  }
  parts.push(text.slice(from));
  return parts;
}

function lowerFirst(name) {
  return name.charAt(0).toLowerCase() + name.slice(1);
}
