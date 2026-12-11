import { ErrorCatalogError } from "./errors.mjs";

export const WEB_ERRORS_TS = "apps/web/src/shared/failure/core/apiErrorCodes.generated.ts";

function camel(code) {
  const [first, ...rest] = code.split(/[._]/);
  return first + rest.filter((word) => word !== "").map((word) => word[0].toUpperCase() + word.slice(1)).join("");
}

function quoted(text) {
  return `'${text}'`;
}

function spellingsOf(code) {
  return code.legacy === undefined ? [code.code] : [code.legacy, code.code];
}

function surfaceBlock(codes, prefix, typeName, kindsName) {
  const spellings = codes.flatMap((code) => spellingsOf(code).map((spelling) => ({ spelling, kind: code.kind })));
  const keys = new Map();
  for (const { spelling } of spellings) {
    const key = camel(spelling);
    if (keys.has(key)) throw new ErrorCatalogError([`${spelling} and ${keys.get(key)} both make the TypeScript name ${key}`]);
    keys.set(key, spelling);
  }
  const lines = [`export const ${prefix}_CODES = [`];
  for (const { spelling } of spellings) lines.push(`${quoted(spelling)},`);
  lines.push("] as const;", `export type ${typeName} = (typeof ${prefix}_CODES)[number];`);
  lines.push(`export const ${kindsName} = {`);
  for (const { spelling, kind } of spellings) lines.push(`${quoted(spelling)}: ${quoted(kind)},`);
  lines.push(`} as const satisfies Record<${typeName}, ServerErrorKind>;`);
  lines.push(`export const ${prefix} = {`);
  for (const [key, spelling] of keys) lines.push(`${key}: ${quoted(spelling)},`);
  lines.push(`} as const satisfies Record<string, ${typeName}>;`);
  return lines;
}

export function webErrorsTs(catalog) {
  const lines = ["export const SERVER_ERROR_KINDS = ["];
  for (const kind of catalog.kinds) lines.push(`${quoted(kind.name)},`);
  lines.push("] as const;", "export type ServerErrorKind = (typeof SERVER_ERROR_KINDS)[number];");
  lines.push("export const SERVER_ERROR_KIND_RETRYABLE = {");
  for (const kind of catalog.kinds) lines.push(`${kind.name}: ${kind.retryable},`);
  lines.push("} as const satisfies Record<ServerErrorKind, boolean>;");
  lines.push(...surfaceBlock(catalog.codes.filter((c) => c.surface === "problem"), "API_ERROR", "ApiErrorCode", "API_ERROR_CODE_KINDS"));
  lines.push(...surfaceBlock(catalog.codes.filter((c) => c.surface === "auth"), "AUTH_ERROR", "AuthErrorCode", "AUTH_ERROR_CODE_KINDS"));
  lines.push("");
  return lines.join("\n");
}
