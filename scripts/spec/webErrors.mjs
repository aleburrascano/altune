import { ErrorCatalogError } from './errors.mjs';

export const WEB_ERRORS_TS = 'apps/web/src/shared/failure/core/apiErrorCodes.generated.ts';

function camel(code) {
  const [first, ...rest] = code.split(/[._]/);
  return (
    first +
    rest
      .filter((word) => word !== '')
      .map((word) => word[0].toUpperCase() + word.slice(1))
      .join('')
  );
}

function quoted(text) {
  return `'${text}'`;
}

function spellingsOf(code) {
  return code.legacy === undefined ? [code.code] : [code.legacy, code.code];
}

function unionType(name, members, exported) {
  return `${exported ? 'export ' : ''}type ${name} = ${members.map(quoted).join(' | ')};`;
}

function surfaceBlock(codes, prefix, typeName, kindsName, readByCode) {
  const spellings = codes.flatMap((code) =>
    spellingsOf(code).map((spelling) => ({ spelling, kind: code.kind })),
  );
  const keys = new Map();
  for (const { spelling } of spellings) {
    const key = camel(spelling);
    if (keys.has(key))
      throw new ErrorCatalogError([
        `${spelling} and ${keys.get(key)} both make the TypeScript name ${key}`,
      ]);
    keys.set(key, spelling);
  }
  const lines = [];
  if (readByCode) {
    lines.push(`export const ${prefix}_CODES = [`);
    for (const { spelling } of spellings) lines.push(`${quoted(spelling)},`);
    lines.push('] as const;', `type ${typeName} = (typeof ${prefix}_CODES)[number];`);
  } else {
    lines.push(
      unionType(
        typeName,
        spellings.map(({ spelling }) => spelling),
        false,
      ),
    );
  }
  if (readByCode) {
    lines.push(`export const ${kindsName} = {`);
    for (const { spelling, kind } of spellings) lines.push(`${quoted(spelling)}: ${quoted(kind)},`);
    lines.push(`} as const satisfies Record<${typeName}, ServerErrorKind>;`);
  }
  lines.push(`export const ${prefix} = {`);
  for (const [key, spelling] of keys) lines.push(`${key}: ${quoted(spelling)},`);
  lines.push(`} as const satisfies Record<string, ${typeName}>;`);
  return lines;
}

export function webErrorsTs(catalog) {
  const lines = [
    unionType(
      'ServerErrorKind',
      catalog.kinds.map((kind) => kind.name),
      true,
    ),
  ];
  lines.push(
    ...surfaceBlock(
      catalog.codes.filter((c) => c.surface === 'problem'),
      'API_ERROR',
      'ApiErrorCode',
      'API_ERROR_CODE_KINDS',
      true,
    ),
  );
  lines.push(
    ...surfaceBlock(
      catalog.codes.filter((c) => c.surface === 'auth'),
      'AUTH_ERROR',
      'AuthErrorCode',
      undefined,
      false,
    ),
  );
  lines.push('');
  return lines.join('\n');
}
