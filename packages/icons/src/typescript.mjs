import { SHAPE_TAGS } from './svg.mjs';

const LINE_WIDTH = 100;
const INDENT = '  ';

function isObject(value) {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function children(value) {
  return Array.isArray(value) ? value : Object.values(value);
}

function forcedBreak(value) {
  if (typeof value === 'string') {
    return false;
  }
  const crowdedObjects =
    Array.isArray(value) &&
    value.length > 1 &&
    value.every((item) => isObject(item) && Object.keys(item).length > 1);
  return crowdedObjects || children(value).some(forcedBreak);
}

function flat(value) {
  if (typeof value === 'string') {
    return `'${value}'`;
  }
  if (Array.isArray(value)) {
    return `[${value.map(flat).join(', ')}]`;
  }
  return `{ ${Object.entries(value)
    .map(([key, item]) => `${key}: ${flat(item)}`)
    .join(', ')} }`;
}

function print(value, depth, used) {
  const oneLine = flat(value);
  if (
    typeof value === 'string' ||
    (!forcedBreak(value) && used + oneLine.length + 1 <= LINE_WIDTH)
  ) {
    return oneLine;
  }
  const pad = INDENT.repeat(depth + 1);
  const close = INDENT.repeat(depth);
  if (Array.isArray(value)) {
    const lines = value.map((item) => `${pad}${print(item, depth + 1, pad.length)},`);
    return `[\n${lines.join('\n')}\n${close}]`;
  }
  const lines = Object.entries(value).map(([key, item]) => {
    const head = `${pad}${key}: `;
    return `${head}${print(item, depth + 1, head.length)},`;
  });
  return `{\n${lines.join('\n')}\n${close}}`;
}

function iconNameType(names) {
  const members = names.map((name) => `'${name}'`);
  const oneLine = `export type IconName = ${members.join(' | ')};`;
  if (oneLine.length <= LINE_WIDTH) {
    return oneLine;
  }
  return `export type IconName =\n${members.map((member) => `  | ${member}`).join('\n')};`;
}

export function typescriptSource(shapesByName) {
  const names = Object.keys(shapesByName).sort();
  const sorted = Object.fromEntries(names.map((name) => [name, shapesByName[name]]));
  const shapesHead =
    'export const ICON_SHAPES: Readonly<Record<IconName, readonly IconShape[]>> = ';
  return [
    `export type IconTag = ${SHAPE_TAGS.map((tag) => `'${tag}'`).join(' | ')};`,
    '',
    'export interface IconShape {',
    '  readonly tag: IconTag;',
    '  readonly attrs: Readonly<Record<string, string>>;',
    '}',
    '',
    iconNameType(names),
    '',
    `${shapesHead}${print(sorted, 0, shapesHead.length)};`,
    '',
  ].join('\n');
}
