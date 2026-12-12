import { ErrorCatalogError } from './errors.mjs';

export const IOS_ERRORS_SWIFT =
  'apps/ios/AltuneKit/Sources/AltuneShared/ApiErrorCode.generated.swift';

const SWIFT_KEYWORDS = new Set([
  'Any',
  'Self',
  'as',
  'await',
  'break',
  'case',
  'catch',
  'class',
  'continue',
  'default',
  'defer',
  'deinit',
  'do',
  'else',
  'enum',
  'extension',
  'fallthrough',
  'false',
  'fileprivate',
  'for',
  'func',
  'guard',
  'if',
  'import',
  'in',
  'init',
  'inout',
  'internal',
  'is',
  'let',
  'nil',
  'open',
  'operator',
  'private',
  'protocol',
  'public',
  'repeat',
  'rethrows',
  'return',
  'self',
  'static',
  'struct',
  'subscript',
  'super',
  'switch',
  'throw',
  'throws',
  'true',
  'try',
  'typealias',
  'var',
  'where',
  'while',
]);

export function swiftName(code) {
  const [first, ...rest] = code.split(/[._]/).filter((word) => word !== '');
  return first + rest.map((word) => word[0].toUpperCase() + word.slice(1)).join('');
}

function spellingsOf(entry) {
  return entry.legacy === undefined ? [entry.code] : [entry.legacy, entry.code];
}

function enumBlock(entries, typeName) {
  const names = new Map();
  const lines = [`public enum ${typeName}: String, Sendable {`];
  for (const entry of entries) {
    for (const spelling of spellingsOf(entry)) {
      const name = swiftName(spelling);
      if (names.has(name))
        throw new ErrorCatalogError([
          `${spelling} and ${names.get(name)} both make the Swift case ${name}`,
        ]);
      names.set(name, spelling);
      const declared = SWIFT_KEYWORDS.has(name) ? `\`${name}\`` : name;
      lines.push(
        name === spelling ? `    case ${declared}` : `    case ${declared} = "${spelling}"`,
      );
    }
  }
  lines.push('}');
  return lines;
}

export function iosErrorsSwift(catalog) {
  const problem = catalog.codes.filter((entry) => entry.surface === 'problem');
  const auth = catalog.codes.filter((entry) => entry.surface === 'auth');
  return [...enumBlock(problem, 'ApiErrorCode'), '', ...enumBlock(auth, 'AuthErrorCode'), ''].join(
    '\n',
  );
}
