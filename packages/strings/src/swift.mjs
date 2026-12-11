import { forPlatform, groupTree, splitPlaceholders } from './source.mjs';

const INDENT = '    ';
const SWIFT_TYPES = { string: 'String', int: 'Int' };

function capitalised(segment) {
  return segment[0].toUpperCase() + segment.slice(1);
}

function escapeLiteral(text) {
  return text
    .replaceAll('\\', '\\\\')
    .replaceAll('"', '\\"')
    .replaceAll('\n', '\\n')
    .replaceAll('\r', '\\r')
    .replaceAll('\t', '\\t');
}

function stringLiteral(text) {
  const body = splitPlaceholders(text)
    .map((part) => (part.arg === undefined ? escapeLiteral(part.literal) : `\\(${part.arg})`))
    .join('');
  return `"${body}"`;
}

function leafLines(indent, name, entry) {
  if (entry.args.length === 0) {
    return [`${indent}public static let ${name} = ${stringLiteral(entry.variants.text)}`];
  }
  const parameters = entry.args.map((arg) => `${arg.name}: ${SWIFT_TYPES[arg.type]}`).join(', ');
  const open = `${indent}public static func ${name}(${parameters}) -> String {`;
  const inner = `${indent}${INDENT}`;
  const body = entry.plural
    ? `count == 1 ? ${stringLiteral(entry.variants.one)} : ${stringLiteral(entry.variants.other)}`
    : stringLiteral(entry.variants.text);
  return [open, `${inner}${body}`, `${indent}}`];
}

function treeLines(level, depth) {
  const indent = INDENT.repeat(depth);
  const lines = [];
  for (const [name, node] of level) {
    if (node instanceof Map) {
      lines.push(`${indent}public enum ${capitalised(name)} {`, ...treeLines(node, depth + 1), `${indent}}`);
    } else {
      lines.push(...leafLines(indent, name, node));
    }
  }
  return lines;
}

export function renderSwift(entries) {
  const tree = groupTree(forPlatform(entries, 'ios'));
  return ['public enum Strings {', ...treeLines(tree, 1), '}', ''].join('\n');
}
