const ROOT_ATTRIBUTES = {
  xmlns: 'http://www.w3.org/2000/svg',
  width: '24',
  height: '24',
  viewBox: '0 0 24 24',
  fill: 'none',
  stroke: 'currentColor',
  'stroke-width': '2',
  'stroke-linecap': 'round',
  'stroke-linejoin': 'round',
};
export const SHAPE_TAGS = ['circle', 'ellipse', 'line', 'path', 'polygon', 'polyline', 'rect'];
const ROOT_PATTERN = /^\s*<svg\s+([^>]*)>([\s\S]*)<\/svg>\s*$/;
const ATTRIBUTE_PATTERN = /([a-zA-Z0-9:-]+)="([^"]*)"/g;
const SHAPE_PATTERN = /<([a-z]+)\s+([^<>]*?)\s*\/>/g;
const GEOMETRY_ATTRIBUTES = [
  'd',
  'cx',
  'cy',
  'r',
  'rx',
  'ry',
  'x',
  'y',
  'x1',
  'y1',
  'x2',
  'y2',
  'width',
  'height',
  'points',
];
const ATTRIBUTE_VALUE_PATTERN = /^[-0-9a-zA-Z .,+]*$/;

function attributesOf(text) {
  return Object.fromEntries(
    [...text.matchAll(ATTRIBUTE_PATTERN)].map(([, name, value]) => [name, value]),
  );
}

function sameAttributes(actual, expected) {
  const names = Object.keys(actual);
  return (
    names.length === Object.keys(expected).length &&
    names.every((name) => actual[name] === expected[name])
  );
}

export function parseSvg(text, file) {
  const root = ROOT_PATTERN.exec(text);
  if (root === null || !sameAttributes(attributesOf(root[1]), ROOT_ATTRIBUTES)) {
    throw new Error(
      `${file} must be a Lucide svg: a 24 by 24 viewBox with a 2 wide round stroke in currentColor and no fill`,
    );
  }
  const body = root[2];
  const shapes = [...body.matchAll(SHAPE_PATTERN)].map(([, tag, attributeText]) => {
    const attrs = attributesOf(attributeText);
    if (!SHAPE_TAGS.includes(tag)) {
      throw new Error(`${file} uses <${tag}>, which the icon component does not draw`);
    }
    for (const [name, value] of Object.entries(attrs)) {
      if (!GEOMETRY_ATTRIBUTES.includes(name) || !ATTRIBUTE_VALUE_PATTERN.test(value)) {
        throw new Error(
          `${file} has an attribute the icon component does not accept: ${name}="${value}"`,
        );
      }
    }
    if (attributeText.replace(ATTRIBUTE_PATTERN, '').trim() !== '') {
      throw new Error(
        `${file} has an attribute that is not written name="value": ${attributeText}`,
      );
    }
    return { tag, attrs };
  });
  if (shapes.length === 0 || body.replace(SHAPE_PATTERN, '').trim() !== '') {
    throw new Error(`${file} holds markup other than self-closing shapes`);
  }
  return shapes;
}
