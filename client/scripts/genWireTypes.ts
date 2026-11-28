import { readFileSync, writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import openapiTS, { astToString, type OpenAPI3 } from 'openapi-typescript';
import { format, resolveConfig } from 'prettier';
import ts from 'typescript';

const SPEC_URL = new URL('../../services/go-api/openapi.json', import.meta.url);
const OUTPUT_URL = new URL('../src/shared/apiClient/core/wire.generated.ts', import.meta.url);
const OUTPUT_PATH = fileURLToPath(OUTPUT_URL);
const REGENERATE = 'npm run gen:wire';
const EMPTY_TABLES = new Set(['webhooks', '$defs', 'operations']);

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

function soleIndexSignatureAsRecord(node: ts.TypeLiteralNode): ts.TypeNode {
  const [only] = node.members;
  if (node.members.length !== 1 || !only || !ts.isIndexSignatureDeclaration(only)) return node;
  return ts.factory.createTypeReferenceNode('Record', [
    ts.factory.createKeywordTypeNode(ts.SyntaxKind.StringKeyword),
    only.type,
  ]);
}

function lintClean(node: ts.Node, context: ts.TransformationContext): ts.Node {
  const visited = ts.visitEachChild(node, (child) => lintClean(child, context), context);
  if (ts.isPropertySignature(visited)) return quoteStatusKey(visited);
  if (ts.isTypeLiteralNode(visited)) return soleIndexSignatureAsRecord(visited);
  return visited;
}

function lintCleanNodes(nodes: ts.Node[]): ts.Node[] {
  return ts.transform(nodes, [(context) => (node) => lintClean(node, context)]).transformed;
}

async function generate(): Promise<string> {
  const spec = JSON.parse(readFileSync(SPEC_URL, 'utf8')) as OpenAPI3;
  const generated = (await openapiTS(spec)).filter((node) => !isEmptyTable(node));
  const ast = lintCleanNodes(generated);
  const source = astToString(ast, { formatOptions: { removeComments: true } });
  const options = await resolveConfig(OUTPUT_PATH);
  return format(source, { ...options, parser: 'typescript' });
}

function readCurrent(): string | null {
  try {
    return readFileSync(OUTPUT_URL, 'utf8');
  } catch {
    return null;
  }
}

async function main(args: readonly string[]): Promise<number> {
  const unknown = args.filter((arg) => arg !== '--check');
  if (unknown.length > 0) {
    console.error(`genWireTypes: unknown argument ${unknown.join(' ')}; the only flag is --check`);
    return 2;
  }
  const generated = await generate();
  if (args.includes('--check')) {
    if (readCurrent() === generated) return 0;
    console.error(
      `genWireTypes: ${OUTPUT_PATH} is stale against services/go-api/openapi.json. Run ${REGENERATE} in client/ and commit the result.`,
    );
    return 1;
  }
  writeFileSync(OUTPUT_URL, generated);
  console.log(`genWireTypes: wrote ${OUTPUT_PATH}`);
  return 0;
}

process.exitCode = await main(process.argv.slice(2));
