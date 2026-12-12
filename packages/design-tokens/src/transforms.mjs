import { colorText, parseColor } from './color.mjs';
import { pixels } from './dimension.mjs';

const SHADOW_COLOR_SEPARATOR = ', ';

function label(token) {
  return token.path.join('.');
}

function text(value, token) {
  if (typeof value !== 'string') {
    throw new Error(`${label(token)}: expected a string`);
  }
  return value;
}

function number(value, token) {
  if (typeof value !== 'number' || !Number.isFinite(value)) {
    throw new Error(`${label(token)}: expected a finite number`);
  }
  return value;
}

function shadow(value, token) {
  if (value === null || typeof value !== 'object' || Array.isArray(value)) {
    throw new Error(`${label(token)}: a shadow is one object with color, offsets, blur and spread`);
  }
  const name = label(token);
  return {
    color: parseColor(value.color, `${name}.color`),
    offsetX: pixels(value.offsetX, `${name}.offsetX`),
    offsetY: pixels(value.offsetY, `${name}.offsetY`),
    blur: pixels(value.blur, `${name}.blur`),
    spread: pixels(value.spread, `${name}.spread`),
  };
}

function shadowText(value, token) {
  const parts = shadow(value, token);
  const lengths = [parts.offsetX, parts.offsetY, parts.blur];
  if (parts.spread !== 0) {
    lengths.push(parts.spread);
  }
  const color = colorText(parts.color, SHADOW_COLOR_SEPARATOR);
  return `${lengths.map((length) => `${length}px`).join(' ')} ${color}`;
}

const SAFE_FONT_FAMILY = /^[A-Za-z_][A-Za-z0-9_-]*$/;

function cssFamily(value, token) {
  const family = text(value, token);
  return SAFE_FONT_FAMILY.test(family) ? family : JSON.stringify(family);
}

const css = {
  color: (value, token) => colorText(parseColor(value, label(token))),
  dimension: (value, token) => `${pixels(value, label(token))}px`,
  number: (value, token) => String(number(value, token)),
  fontFamily: cssFamily,
  shadow: shadowText,
};

const typescript = {
  color: (value, token) => colorText(parseColor(value, label(token))),
  dimension: (value, token) => pixels(value, label(token)),
  number,
  fontFamily: text,
  shadow: shadowText,
};

function swiftColor(value, token) {
  const { components, alpha } = parseColor(value, label(token));
  const [red, green, blue] = components;
  return {
    literal: `SwiftUI.Color(.sRGB, red: ${red}, green: ${green}, blue: ${blue}, opacity: ${alpha})`,
  };
}

function swiftLength(value, token) {
  return { type: 'CGFloat', literal: String(pixels(value, label(token))) };
}

function swiftShadow(value, token) {
  const parts = shadow(value, token);
  return {
    members: {
      color: swiftColor(value.color, token),
      offsetX: swiftLength({ value: parts.offsetX, unit: 'px' }, token),
      offsetY: swiftLength({ value: parts.offsetY, unit: 'px' }, token),
      blur: swiftLength({ value: parts.blur, unit: 'px' }, token),
      spread: swiftLength({ value: parts.spread, unit: 'px' }, token),
    },
  };
}

const swift = {
  color: swiftColor,
  dimension: swiftLength,
  number: (value, token) => ({ type: 'Double', literal: String(number(value, token)) }),
  fontFamily: (value, token) => ({ type: 'String', literal: JSON.stringify(text(value, token)) }),
  shadow: swiftShadow,
};

function transformFor(platform, table, problems) {
  return {
    type: 'value',
    transform: (token) => {
      try {
        const convert = table[token.$type];
        if (convert === undefined) {
          throw new Error(
            `${label(token)}: no ${platform} output for $type ${JSON.stringify(token.$type)}`,
          );
        }
        return convert(token.$value, token);
      } catch (error) {
        problems.push(error.message);
        throw error;
      }
    },
  };
}

export function createTransforms(problems) {
  return {
    'altune/name': { type: 'name', transform: label },
    'altune/css': transformFor('css', css, problems),
    'altune/typescript': transformFor('typescript', typescript, problems),
    'altune/swift': transformFor('swift', swift, problems),
  };
}
