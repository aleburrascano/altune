import { createRequire } from 'node:module';
import { join, relative, sep } from 'node:path';

const TEST_PATH = /(^|\/)(__tests__|__mocks__|testing|jest)\/|\.(test|spec)\.[cm]?[jt]sx?$/;
const GENERATED_PATH = /(^|\/)generated\/|\.generated\.[jt]s$/;

export function isTestPath(rel) {
  return TEST_PATH.test(rel);
}

export function isGeneratedPath(rel) {
  return GENERATED_PATH.test(rel);
}

export function loadProgram(root, app) {
  const dir = join(root, 'apps', app);
  let ts;
  try {
    ts = createRequire(join(dir, 'package.json'))('typescript');
  } catch {
    throw new Error(
      `typescript is not installed under apps/${app}/node_modules; run bash scripts/runner/worktree-deps.sh apps/${app}`,
    );
  }
  const configPath = ts.findConfigFile(dir, ts.sys.fileExists, 'tsconfig.json');
  if (!configPath) throw new Error(`apps/${app}/tsconfig.json is missing`);
  const read = ts.readConfigFile(configPath, ts.sys.readFile);
  if (read.error) throw new Error(ts.flattenDiagnosticMessageText(read.error.messageText, '\n'));
  const config = ts.parseJsonConfigFileContent(read.config, ts.sys, dir);
  const program = ts.createProgram(config.fileNames, { ...config.options, noEmit: true });
  const rel = (file) => relative(dir, file).split(sep).join('/');
  const files = program
    .getSourceFiles()
    .filter((file) => !file.isDeclarationFile && !rel(file.fileName).startsWith('..'))
    .map((file) => ({ file, rel: rel(file.fileName) }));
  return { ts, program, checker: program.getTypeChecker(), files };
}

export function walk(ts, node, visit) {
  visit(node);
  ts.forEachChild(node, (child) => walk(ts, child, visit));
}

export function resolveSymbol(ts, checker, identifier) {
  const parent = identifier.parent;
  let symbol =
    parent && ts.isShorthandPropertyAssignment(parent) && parent.name === identifier
      ? checker.getShorthandAssignmentValueSymbol(parent)
      : checker.getSymbolAtLocation(identifier);
  if (symbol && symbol.flags & ts.SymbolFlags.Alias) symbol = checker.getAliasedSymbol(symbol);
  return symbol;
}

export function propertyDeclarations(checker, type, name) {
  const found = [];
  const parts = type.isUnion() ? type.types : [type];
  for (const part of parts) {
    const symbol = checker.getPropertyOfType(part, name);
    if (symbol?.declarations) found.push(...symbol.declarations);
  }
  return found;
}
