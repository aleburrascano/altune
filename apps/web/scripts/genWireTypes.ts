import { spawnSync } from 'node:child_process';
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
import openapiTS, { astToString, type OpenAPI3 } from 'openapi-typescript';
import ts from 'typescript';

const SPEC_URL = new URL('../../api/openapi.json', import.meta.url);
const OUTPUT_URL = new URL('../src/generated/wire.generated.ts', import.meta.url);
const OUTPUT_PATH = fileURLToPath(OUTPUT_URL);
const MISE_RUN_PATH = fileURLToPath(new URL('../../../scripts/check/mise-run.sh', import.meta.url));
const CODES_URL = new URL('../src/shared/failure/core/apiErrorCodes.generated.ts', import.meta.url);
const CODES_PATH = fileURLToPath(CODES_URL);
const PLAIN_KEY = /^[A-Za-z_$][A-Za-z0-9_$]*$/;
const REGENERATE = 'npm run gen:wire';
const EMPTY_TABLES = new Set(['webhooks', '$defs', 'operations']);
const PROBLEM_CODE_LIST_MIN = 20;
const API_ERROR_CODE = 'ApiErrorCode';
const API_ERROR_CODE_IMPORT = `import type { ${API_ERROR_CODE} } from '@shared/failure';`;
const HOIST_MIN_CHARS = 30;
const SHARED_SHAPE = 'SharedShape';
const COMPOSE_MIN_MEMBERS = 8;
function isEmptyTable(node: ts.Node): boolean {
  return ts.isTypeAliasDeclaration(node) && EMPTY_TABLES.has(node.name.text);
}

function quoteStatusKey(node: ts.PropertySignature): ts.PropertySignature {
  if (!ts.isNumericLiteral(node.name)) return node;
  return ts.factory.updatePropertySignature(
    node,
    node.modifiers,
    ts.factory.createStringLiteral(node.name.text),
    node.questionToken,
    node.type,
  );
}

const EXIT_USAGE = 2;
const ARGS_AFTER_NODE_AND_SCRIPT = 2;

function asReadonly(node: ts.PropertySignature): ts.PropertySignature {
  const modifiers = node.modifiers ?? ts.factory.createNodeArray();
  if (modifiers.some((modifier) => modifier.kind === ts.SyntaxKind.ReadonlyKeyword)) return node;
  return ts.factory.updatePropertySignature(
    node,
    [ts.factory.createModifier(ts.SyntaxKind.ReadonlyKeyword), ...modifiers],
    node.name,
    node.questionToken,
    node.type,
  );
}

function isAbsentMember(member: ts.TypeElement): boolean {
  return (
    ts.isPropertySignature(member) &&
    member.questionToken !== undefined &&
    member.type?.kind === ts.SyntaxKind.NeverKeyword
  );
}

function withoutAbsentMembers(node: ts.InterfaceDeclaration | ts.TypeLiteralNode): ts.Node {
  const present = node.members.filter((member) => !isAbsentMember(member));
  if (present.length === node.members.length) return node;
  if (ts.isInterfaceDeclaration(node)) {
    return ts.factory.updateInterfaceDeclaration(
      node,
      node.modifiers,
      node.name,
      node.typeParameters,
      node.heritageClauses,
      present,
    );
  }
  return ts.factory.updateTypeLiteralNode(node, ts.factory.createNodeArray(present));
}

function soleIndexSignatureAsRecord(node: ts.TypeLiteralNode): ts.TypeNode {
  const [only] = node.members;
  if (node.members.length !== 1 || !only || !ts.isIndexSignatureDeclaration(only)) return node;
  return ts.factory.createTypeReferenceNode('Record', [
    ts.factory.createKeywordTypeNode(ts.SyntaxKind.StringKeyword),
    only.type,
  ]);
}

function isProblemCodeList(node: ts.PropertySignature): boolean {
  return (
    ts.isIdentifier(node.name) &&
    node.name.text === 'code' &&
    node.type !== undefined &&
    ts.isUnionTypeNode(node.type) &&
    node.type.types.length >= PROBLEM_CODE_LIST_MIN
  );
}

function problemCodeAsApiErrorCode(node: ts.PropertySignature): ts.PropertySignature {
  return ts.factory.updatePropertySignature(
    node,
    node.modifiers,
    node.name,
    node.questionToken,
    ts.factory.createTypeReferenceNode(API_ERROR_CODE),
  );
}

function isEmptyParameters(node: ts.PropertySignature): boolean {
  return (
    ts.isIdentifier(node.name) &&
    node.name.text === 'parameters' &&
    node.type !== undefined &&
    ts.isTypeLiteralNode(node.type) &&
    node.type.members.length === 0
  );
}

function lintClean(node: ts.Node, context: ts.TransformationContext): ts.Node | undefined {
  const visited = ts.visitEachChild(node, (child) => lintClean(child, context), context);
  if (ts.isPropertySignature(visited) && isEmptyParameters(visited)) return undefined;
  if (ts.isPropertySignature(visited) && isProblemCodeList(visited)) {
    return problemCodeAsApiErrorCode(visited);
  }
  if (ts.isPropertySignature(visited)) return quoteStatusKey(asReadonly(visited));
  if (ts.isInterfaceDeclaration(visited)) return withoutAbsentMembers(visited);
  if (ts.isTypeLiteralNode(visited)) {
    const present = withoutAbsentMembers(visited);
    return ts.isTypeLiteralNode(present) ? soleIndexSignatureAsRecord(present) : present;
  }
  return visited;
}

function lintCleanNodes(nodes: ts.Node[]): ts.Node[] {
  return ts.transform(nodes, [(context) => (node) => lintClean(node, context) ?? node]).transformed;
}

function isRepeatable(node: ts.Node): node is ts.TypeLiteralNode | ts.UnionTypeNode {
  return ts.isTypeLiteralNode(node) || ts.isUnionTypeNode(node);
}

const TEXT_FILE = ts.createSourceFile('wire.ts', '', ts.ScriptTarget.Latest);
const TEXT_PRINTER = ts.createPrinter({ removeComments: true });

function textOf(node: ts.Node): string {
  return TEXT_PRINTER.printNode(ts.EmitHint.Unspecified, node, TEXT_FILE);
}

function hoistRepeatedShapes(nodes: ts.Node[]): ts.Node[] {
  function isLarge(node: ts.Node): node is ts.TypeLiteralNode | ts.UnionTypeNode {
    return isRepeatable(node) && textOf(node).length >= HOIST_MIN_CHARS;
  }

  const counts = new Map<string, number>();
  function count(node: ts.Node): void {
    if (isLarge(node)) {
      const text = textOf(node);
      const seen = counts.get(text) ?? 0;
      counts.set(text, seen + 1);
      if (seen > 0) return;
    }
    ts.forEachChild(node, count);
  }
  nodes.forEach(count);

  const aliases = new Map<string, string>();
  const declarations: ts.Node[] = [];
  function hoist(node: ts.Node, context: ts.TransformationContext): ts.Node {
    if (isLarge(node) && (counts.get(textOf(node)) ?? 0) > 1) {
      const text = textOf(node);
      const known = aliases.get(text);
      if (known !== undefined) return ts.factory.createTypeReferenceNode(known);
      const name = `${SHARED_SHAPE}${aliases.size + 1}`;
      aliases.set(text, name);
      const body = ts.visitEachChild(node, (child) => hoist(child, context), context);
      declarations.push(
        ts.isTypeLiteralNode(body)
          ? ts.factory.createInterfaceDeclaration(
              undefined,
              name,
              undefined,
              undefined,
              body.members,
            )
          : ts.factory.createTypeAliasDeclaration(undefined, name, undefined, body),
      );
      return ts.factory.createTypeReferenceNode(name);
    }
    return ts.visitEachChild(node, (child) => hoist(child, context), context);
  }
  const rewritten = ts.transform(nodes, [(context) => (node) => hoist(node, context)]).transformed;
  return [...rewritten, ...declarations];
}

interface SchemaObject extends ts.PropertySignature {
  type: ts.TypeLiteralNode;
}

function isSchemaObject(node: ts.TypeElement): node is SchemaObject {
  return ts.isPropertySignature(node) && node.type !== undefined && ts.isTypeLiteralNode(node.type);
}

function composeSupersets(nodes: ts.Node[]): ts.Node[] {
  function nameOf(node: ts.PropertySignature): string {
    return ts.isIdentifier(node.name) || ts.isStringLiteral(node.name) ? node.name.text : '';
  }

  function compose(schemas: ts.TypeLiteralNode): ts.TypeLiteralNode {
    const objects = schemas.members.filter(isSchemaObject);
    const bases = new Map<string, string>();
    const members = schemas.members.map((member) => {
      if (!isSchemaObject(member)) return member;
      const own = new Set(member.type.members.map(textOf));
      const base = objects.find(
        (other) =>
          other !== member &&
          other.type.members.length >= COMPOSE_MIN_MEMBERS &&
          other.type.members.length < own.size &&
          other.type.members.every((entry) => own.has(textOf(entry))) &&
          !bases.has(nameOf(other)),
      );
      if (base === undefined) return member;
      bases.set(nameOf(member), nameOf(base));
      const inBase = new Set(base.type.members.map(textOf));
      const extra = ts.factory.createTypeLiteralNode(
        member.type.members.filter((entry) => !inBase.has(textOf(entry))),
      );
      const baseRef = ts.factory.createIndexedAccessTypeNode(
        ts.factory.createIndexedAccessTypeNode(
          ts.factory.createTypeReferenceNode('components'),
          ts.factory.createLiteralTypeNode(ts.factory.createStringLiteral('schemas')),
        ),
        ts.factory.createLiteralTypeNode(ts.factory.createStringLiteral(nameOf(base))),
      );
      return ts.factory.updatePropertySignature(
        member,
        member.modifiers,
        member.name,
        member.questionToken,
        ts.factory.createIntersectionTypeNode([baseRef, extra]),
      );
    });
    return ts.factory.updateTypeLiteralNode(schemas, ts.factory.createNodeArray(members));
  }

  function visit(node: ts.Node, context: ts.TransformationContext): ts.Node {
    const visited = ts.visitEachChild(node, (child) => visit(child, context), context);
    if (ts.isInterfaceDeclaration(visited) && visited.name.text === 'components') {
      const members = visited.members.map((member) =>
        ts.isPropertySignature(member) &&
        ts.isIdentifier(member.name) &&
        member.name.text === 'schemas' &&
        member.type !== undefined &&
        ts.isTypeLiteralNode(member.type)
          ? ts.factory.updatePropertySignature(
              member,
              member.modifiers,
              member.name,
              member.questionToken,
              compose(member.type),
            )
          : member,
      );
      return ts.factory.updateInterfaceDeclaration(
        visited,
        visited.modifiers,
        visited.name,
        visited.typeParameters,
        visited.heritageClauses,
        members,
      );
    }
    return visited;
  }
  return ts.transform(nodes, [(context) => (node) => visit(node, context)]).transformed;
}

function usesApiErrorCode(source: string): boolean {
  return new RegExp(`\\b${API_ERROR_CODE}\\b`).test(source);
}

type Rec = Record<string, unknown>;

function isRec(value: unknown): value is Rec {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function schemaNamed(spec: OpenAPI3, name: string): Rec {
  const schema: unknown = spec.components?.schemas?.[name];
  if (!isRec(schema)) throw new Error(`genWireTypes: the spec has no ${name} schema`);
  return schema;
}

function problemCodes(spec: OpenAPI3): string[] {
  const code = schemaNamed(spec, 'Problem').properties;
  const list = isRec(code) && isRec(code.code) ? code.code.enum : undefined;
  if (!Array.isArray(list) || !list.every((item) => typeof item === 'string')) {
    throw new Error('genWireTypes: Problem.code is not an enum of strings');
  }
  return list;
}

function codeKinds(spec: OpenAPI3, codes: readonly string[]): Map<string, string> {
  const properties = schemaNamed(spec, 'ErrorCodeKinds').properties;
  const kinds = new Map<string, string>();
  for (const code of codes) {
    const entry = isRec(properties) ? properties[code] : undefined;
    if (!isRec(entry) || typeof entry.const !== 'string') {
      throw new Error(`genWireTypes: ErrorCodeKinds has no kind for ${code}`);
    }
    kinds.set(code, entry.const);
  }
  return kinds;
}

function renderErrorCodes(spec: OpenAPI3): string {
  const codes = problemCodes(spec);
  const kinds = codeKinds(spec, codes);
  function key(name: string): string {
    return PLAIN_KEY.test(name) ? name : `'${name}'`;
  }
  const lines = ['export const API_ERROR_CODES = ['];
  for (const code of codes) lines.push(`  '${code}',`);
  lines.push('] as const;', '', 'export const API_ERROR_CODE_KINDS = {');
  for (const code of codes) lines.push(`  ${key(code)}: '${kinds.get(code)}',`);
  lines.push('} as const satisfies Record<(typeof API_ERROR_CODES)[number], string>;', '');
  return lines.join('\n');
}

async function generate(spec: OpenAPI3): Promise<string> {
  const generated = (await openapiTS(spec, { immutable: true })).filter(
    (node) => !isEmptyTable(node),
  );
  const ast = hoistRepeatedShapes(composeSupersets(lintCleanNodes(generated)));
  const printed = astToString(ast, { formatOptions: { removeComments: true } });
  const source = usesApiErrorCode(printed) ? `${API_ERROR_CODE_IMPORT}\n${printed}` : printed;
  return formatWithBiome(source);
}

function formatWithBiome(source: string): string {
  const res = spawnSync(
    'bash',
    [MISE_RUN_PATH, 'biome', 'format', `--stdin-file-path=${OUTPUT_PATH}`],
    { input: source, encoding: 'utf8' },
  );
  if (res.status !== 0) {
    throw new Error(`biome could not format the generated types: ${res.stderr || res.stdout}`);
  }
  return res.stdout;
}

function readCurrent(url: URL): string | null {
  try {
    return readFileSync(url, 'utf8');
  } catch {
    return null;
  }
}

async function main(args: readonly string[]): Promise<number> {
  const unknown = args.filter((arg) => arg !== '--check');
  if (unknown.length > 0) {
    console.error(`genWireTypes: unknown argument ${unknown.join(' ')}; the only flag is --check`);
    return EXIT_USAGE;
  }
  const spec: OpenAPI3 = JSON.parse(readFileSync(SPEC_URL, 'utf8'));
  const outputs = [
    { url: OUTPUT_URL, path: OUTPUT_PATH, text: await generate(spec) },
    { url: CODES_URL, path: CODES_PATH, text: renderErrorCodes(spec) },
  ];
  if (args.includes('--check')) {
    const stale = outputs.filter((output) => readCurrent(output.url) !== output.text);
    for (const output of stale) {
      console.error(
        `genWireTypes: ${output.path} is stale against apps/api/openapi.json. Run ${REGENERATE} in apps/web/ and commit the result.`,
      );
    }
    return stale.length === 0 ? 0 : 1;
  }
  for (const output of outputs) {
    mkdirSync(dirname(output.path), { recursive: true });
    writeFileSync(output.url, output.text);
    console.log(`genWireTypes: wrote ${output.path}`);
  }
  return 0;
}

process.exitCode = await main(process.argv.slice(ARGS_AFTER_NODE_AND_SCRIPT));
