const SCHEMES = ['light', 'dark'];
const COLOR_GROUP = 'color';
const IDENTIFIER = /^[A-Za-z_$][A-Za-z0-9_$]*$/;
const SWIFT_IDENTIFIER = /^[A-Za-z_][A-Za-z0-9_]*$/;
const TS_INDENT = '  ';
const SWIFT_INDENT = '    ';

function kebab(segments) {
  return segments
    .map((segment) => segment.replace(/([a-z0-9])([A-Z])/g, '$1-$2').toLowerCase())
    .join('-');
}

function sameNames(left, right) {
  return left.length === right.length && left.every((name, index) => name === right[index]);
}

function colorNamesBy(tokens) {
  const names = new Map(SCHEMES.map((scheme) => [scheme, []]));
  for (const { path } of tokens) {
    if (path[0] === COLOR_GROUP && names.has(path[1])) {
      names.get(path[1]).push(path.slice(2).join('.'));
    }
  }
  return names;
}

function readTokens(dictionary) {
  const tokens = dictionary.allTokens;
  const names = colorNamesBy(tokens);
  const [first, ...others] = SCHEMES.map((scheme) => [...names.get(scheme)].sort());
  for (const other of others) {
    if (!sameNames(first, other)) {
      throw new Error(`the ${SCHEMES.join(' and ')} colors must define the same tokens`);
    }
  }
  return tokens;
}

function buildTree(tokens) {
  const root = { entries: new Map() };
  for (const token of tokens) {
    let node = root;
    for (const key of token.path.slice(0, -1)) {
      if (!node.entries.has(key)) {
        node.entries.set(key, { entries: new Map() });
      }
      node = node.entries.get(key);
    }
    node.entries.set(token.path.at(-1), { value: token.$value });
  }
  return root;
}

function isLeaf(node) {
  return 'value' in node;
}

function tsKey(key) {
  return IDENTIFIER.test(key) ? key : `'${key}'`;
}

function tsLiteral(value) {
  if (typeof value === 'string') {
    return `'${value.replaceAll('\\', '\\\\').replaceAll("'", "\\'")}'`;
  }
  return String(value);
}

function tsNode(node, depth) {
  if (isLeaf(node)) {
    return tsLiteral(node.value);
  }
  const inner = TS_INDENT.repeat(depth + 1);
  const lines = [...node.entries].map(([key, child]) => `${inner}${tsKey(key)}: ${tsNode(child, depth + 1)},`);
  return `{\n${lines.join('\n')}\n${TS_INDENT.repeat(depth)}}`;
}

export function typescriptFormat({ dictionary }) {
  const root = buildTree(readTokens(dictionary));
  const exports = [...root.entries].map(([name, node]) => `export const ${name} = ${tsNode(node, 0)} as const;`);
  return `${exports.join('\n\n')}\n`;
}

function cssLine(path, value) {
  return `  --${kebab(path)}: ${value};`;
}

const HEX_COLOR = /#[0-9A-Fa-f]{3,8}\b/g;
const COMMA_WITHOUT_SPACE = /,(?=\S)/g;

function cssValue(value) {
  return String(value)
    .replace(HEX_COLOR, (hex) => hex.toLowerCase())
    .replace(COMMA_WITHOUT_SPACE, ', ');
}

export function cssFormat({ dictionary }) {
  const tokens = readTokens(dictionary);
  const names = new Set();
  const themed = new Map();
  const plain = [];
  for (const { path, $value } of tokens) {
    const isThemed = path[0] === COLOR_GROUP && SCHEMES.includes(path[1]);
    const name = kebab(isThemed ? [COLOR_GROUP, ...path.slice(2)] : path);
    const key = `${isThemed ? path[1] : ''}/${name}`;
    if (names.has(key)) {
      throw new Error(`${path.join('.')}: the custom property --${name} is already taken`);
    }
    names.add(key);
    if (isThemed) {
      themed.set(name, { ...themed.get(name), [path[1]]: $value });
    } else {
      plain.push(`  --${name}: ${cssValue($value)};`);
    }
  }
  const themedLines = [...themed].map(
    ([name, values]) =>
      `  --${name}: light-dark(${cssValue(values.light)}, ${cssValue(values.dark)});`,
  );
  const blocks = [
    [':root {', '  color-scheme: light dark;', ...themedLines, ...plain, '}'],
    [":root[data-theme='light'] {", '  color-scheme: light;', '}'],
    [":root[data-theme='dark'] {", '  color-scheme: dark;', '}'],
  ];
  return `${blocks.map((block) => block.join('\n')).join('\n\n')}\n`;
}

function pascal(name) {
  return `${name[0].toUpperCase()}${name.slice(1)}`;
}

function swiftName(name) {
  const identifier = /^[0-9]/.test(name) ? `_${name}` : name;
  if (!SWIFT_IDENTIFIER.test(identifier)) {
    throw new Error(`${name}: cannot be a Swift identifier`);
  }
  return identifier;
}

function swiftMember(name, descriptor, pad) {
  const type = descriptor.type === undefined ? '' : `: ${descriptor.type}`;
  return `${pad}public static let ${swiftName(name)}${type} = ${descriptor.literal}`;
}

function swiftLines(name, node, depth) {
  const pad = SWIFT_INDENT.repeat(depth);
  if (isLeaf(node) && node.value.members === undefined) {
    return [swiftMember(name, node.value, pad)];
  }
  const members = isLeaf(node)
    ? Object.entries(node.value.members).map(([key, descriptor]) => swiftMember(key, descriptor, SWIFT_INDENT.repeat(depth + 1)))
    : [...node.entries].flatMap(([key, child]) => swiftLines(key, child, depth + 1));
  return [`${pad}public enum ${pascal(swiftName(name))} {`, ...members, `${pad}}`];
}

export function swiftFormat({ dictionary }) {
  const root = buildTree(readTokens(dictionary));
  const groups = [...root.entries].map(([name, node]) => swiftLines(name, node, 1).join('\n'));
  return `import SwiftUI\n\npublic enum Tokens {\n${groups.join('\n\n')}\n}\n`;
}

export const formats = {
  'altune/css': cssFormat,
  'altune/typescript': typescriptFormat,
  'altune/swift': swiftFormat,
};
