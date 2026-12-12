import { forPlatform, groupTree, splitPlaceholders } from './source.mjs';

const INDENT = '    ';
const SWIFT_TYPES = { string: 'String', int: 'Int' };
const LINE_WIDTH = 100;
const BRANCH_INDENT = 8;
const FILE_LINE_BUDGET = 300;
const ROOT_FILE = 'Strings.swift';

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

function body(text) {
  return splitPlaceholders(text)
    .map((part) => (part.arg === undefined ? escapeLiteral(part.literal) : `\\(${part.arg})`))
    .join('');
}

function continuationLines(content, width) {
  const words = content.split(/(?<= )/);
  const lines = [];
  let line = '';
  for (const word of words) {
    if (line.length > 0 && line.length + word.length > width) {
      lines.push(line);
      line = '';
    }
    line += word;
  }
  lines.push(line);
  return lines;
}

function stringLiteral(text, indent) {
  const content = body(text);
  if (indent.length + BRANCH_INDENT + content.length + 2 <= LINE_WIDTH) {
    return [`"${content}"`];
  }
  const inner = `${indent}${INDENT}`;
  const width = LINE_WIDTH - inner.length - 2;
  const lines = continuationLines(content, width).map(
    (line, index, all) => `${inner}${line}${index < all.length - 1 ? '\\' : ''}`,
  );
  return ['"""', ...lines, `${inner}"""`];
}

function joinLiteral(lead, literal) {
  return [`${lead}${literal[0]}`, ...literal.slice(1)];
}

function leafLines(indent, name, entry) {
  const inner = `${indent}${INDENT}`;
  if (entry.args.length === 0) {
    return joinLiteral(
      `${indent}public static let ${name} = `,
      stringLiteral(entry.variants.text, indent),
    );
  }
  const parameters = entry.args.map((arg) => `${arg.name}: ${SWIFT_TYPES[arg.type]}`).join(', ');
  const open = `${indent}public static func ${name}(${parameters}) -> String {`;
  if (!entry.plural) {
    return [open, ...joinLiteral(inner, stringLiteral(entry.variants.text, inner)), `${indent}}`];
  }
  const one = stringLiteral(entry.variants.one, inner);
  const other = stringLiteral(entry.variants.other, inner);
  const lines = joinLiteral(`${inner}count == 1 ? `, one);
  const tail = joinLiteral(' : ', other);
  lines[lines.length - 1] += tail[0];
  return [open, ...lines, ...tail.slice(1), `${indent}}`];
}

function blocksOf(level, path) {
  const target = ['Strings', ...path].join('.');
  const enums = [];
  const leaves = [];
  const children = [];
  for (const [name, node] of level) {
    if (node instanceof Map) {
      enums.push(`${INDENT}public enum ${capitalised(name)} {}`);
      children.push(...blocksOf(node, [...path, capitalised(name)]));
    } else {
      leaves.push(...leafLines(INDENT, name, node));
    }
  }
  return [[`extension ${target} {`, ...enums, ...leaves, '}'], ...children];
}

function packBlocks(area, blocks) {
  const files = [[]];
  let used = 0;
  for (const block of blocks) {
    if (block.length > FILE_LINE_BUDGET) {
      throw new Error(
        `${area}: one group needs ${block.length} lines, over the ${FILE_LINE_BUDGET} a file may hold`,
      );
    }
    if (used + block.length > FILE_LINE_BUDGET) {
      files.push([]);
      used = 0;
    }
    files.at(-1).push(block);
    used += block.length + 1;
  }
  return files;
}

export function swiftFileName(area, index) {
  return `Strings+${capitalised(area)}${index === 0 ? '' : String(index + 1)}.swift`;
}

export function renderSwift(entries) {
  const ios = forPlatform(entries, 'ios');
  const files = new Map([[ROOT_FILE, 'public enum Strings {}\n']]);
  const areas = [...new Set(ios.map(({ area }) => area))];
  for (const area of areas) {
    const tree = groupTree(ios.filter((entry) => entry.area === area));
    const areaLevel = tree.get(area);
    const root = [`extension Strings {`, `${INDENT}public enum ${capitalised(area)} {}`, '}'];
    const blocks = [root, ...blocksOf(areaLevel, [capitalised(area)])];
    packBlocks(area, blocks).forEach((fileBlocks, index) => {
      files.set(
        swiftFileName(area, index),
        `${fileBlocks.map((block) => block.join('\n')).join('\n\n')}\n`,
      );
    });
  }
  return files;
}
