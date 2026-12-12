import { forPlatform, groupTree, splitPlaceholders } from './source.mjs';

const INDENT = '  ';
const LINE_WIDTH = 100;
const SHORT_KEY_LENGTH = 4;
const TS_TYPES = { string: 'string', int: 'number' };

function stringLiteral(text) {
  const singles = text.split("'").length - 1;
  const doubles = text.split('"').length - 1;
  const quote = singles > doubles ? '"' : "'";
  const escaped = text
    .replaceAll('\\', '\\\\')
    .replaceAll(quote, `\\${quote}`)
    .replaceAll('\n', '\\n')
    .replaceAll('\r', '\\r')
    .replaceAll('\t', '\\t');
  return `${quote}${escaped}${quote}`;
}

function templateLiteral(text) {
  const body = splitPlaceholders(text)
    .map((part) =>
      part.arg === undefined
        ? part.literal
            .replaceAll('\\', '\\\\')
            .replaceAll('`', '\\`')
            .replaceAll('${', '\\${')
            .replaceAll('\n', '\\n')
            .replaceAll('\r', '\\r')
            .replaceAll('\t', '\\t')
        : `\${a.${part.arg}}`,
    )
    .join('');
  return `\`${body}\``;
}

function interfaceName(entry) {
  const stem = entry.segments
    .map((segment) => segment[0].toUpperCase() + segment.slice(1))
    .join('');
  return `${stem}Args`;
}

function interfaceLines(entry) {
  const fields = entry.args.map(
    ({ name, type }) => `${INDENT}readonly ${name}: ${TS_TYPES[type]};`,
  );
  return [`interface ${interfaceName(entry)} {`, ...fields, '}'];
}

function functionLines(indent, name, entry) {
  const head = `${indent}${name}: (a: ${interfaceName(entry)}) =>`;
  if (head.length > LINE_WIDTH) {
    throw new Error(`${entry.key}: the TypeScript signature is longer than ${LINE_WIDTH} columns`);
  }
  const inner = `${indent}${INDENT}`;
  if (!entry.plural) {
    const body = templateLiteral(entry.variants.text);
    return `${head} ${body},`.length <= LINE_WIDTH
      ? [`${head} ${body},`]
      : [head, `${inner}${body},`];
  }
  const test = 'a.count === 1';
  const one = templateLiteral(entry.variants.one);
  const other = templateLiteral(entry.variants.other);
  const flat = `${test} ? ${one} : ${other}`;
  if (`${head} (${flat}),`.length <= LINE_WIDTH) {
    return [`${head} (${flat}),`];
  }
  if (`${inner}${flat},`.length <= LINE_WIDTH) {
    return [head, `${inner}${flat},`];
  }
  return [head, `${inner}${test}`, `${inner}${INDENT}? ${one}`, `${inner}${INDENT}: ${other},`];
}

function leafLines(indent, name, entry) {
  if (entry.args.length === 0) {
    const text = stringLiteral(entry.variants.text);
    const flat = `${indent}${name}: ${text},`;
    const broken = `${indent}${INDENT}${text},`;
    return flat.length <= LINE_WIDTH || name.length <= SHORT_KEY_LENGTH
      ? [flat]
      : [`${indent}${name}:`, broken];
  }
  return functionLines(indent, name, entry);
}

function treeLines(level, depth) {
  const indent = INDENT.repeat(depth);
  const lines = [];
  for (const [name, node] of level) {
    if (node instanceof Map) {
      lines.push(`${indent}${name}: {`, ...treeLines(node, depth + 1), `${indent}},`);
    } else {
      lines.push(...leafLines(indent, name, node));
    }
  }
  return lines;
}

function checkedInterfaces(entries) {
  const names = new Map();
  for (const entry of entries.filter(({ args }) => args.length > 0)) {
    const name = interfaceName(entry);
    if (names.has(name)) {
      throw new Error(
        `${entry.key} and ${names.get(name)} would both be the type ${name}; rename one segment`,
      );
    }
    names.set(name, entry.key);
  }
  return entries
    .filter(({ args }) => args.length > 0)
    .flatMap((entry) => [...interfaceLines(entry), '']);
}

export function renderTypescript(entries) {
  const web = forPlatform(entries, 'web');
  const tree = groupTree(web);
  return [
    ...checkedInterfaces(web),
    'export const strings = {',
    ...treeLines(tree, 1),
    '} as const;',
    '',
  ].join('\n');
}
