import * as fs from 'node:fs';
import * as path from 'node:path';

import ts from 'typescript';

const SRC_ROOT = path.join(process.cwd(), 'src');
if (!fs.existsSync(SRC_ROOT)) {
  throw new Error(
    `expected ${SRC_ROOT} to exist — this suite resolves paths from process.cwd(), which must be client`,
  );
}
const AUTH_DIR = path.join(SRC_ROOT, 'shared', 'auth');
const TYPESCRIPT_FILE_NAME = /\.tsx?$/;
const AUTH_PATH = '/auth/v1';
const CONSOLE_LOG_CALL = /console\.log\(/;
const ASYNC_STORAGE_REFERENCE = /AsyncStorage|async-storage/;
const TOKEN_INSPECTION = /atob\(|jwt-decode|jwtDecode|\.split\(['"]\.['"]\)/;

function listSourceFiles(dir: string): string[] {
  const files: string[] = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    if (entry.name === '__tests__' || entry.name === 'node_modules') continue;
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      files.push(...listSourceFiles(full));
    } else if (TYPESCRIPT_FILE_NAME.test(entry.name) && !entry.name.endsWith('.d.ts')) {
      files.push(full);
    }
  }
  return files;
}

function parseSource(file: string): ts.SourceFile {
  return ts.createSourceFile(file, fs.readFileSync(file, 'utf8'), ts.ScriptTarget.Latest, true);
}

function isAuthPathValue(node: ts.Node): boolean {
  const isText = ts.isStringLiteral(node) || ts.isTemplateLiteralToken(node);
  return isText && node.text.includes(AUTH_PATH) && !ts.isPropertySignature(node.parent);
}

function holdsAuthPathAsValue(node: ts.Node): boolean {
  return isAuthPathValue(node) || ts.forEachChild(node, holdsAuthPathAsValue) === true;
}

function holds(code: string): boolean {
  return holdsAuthPathAsValue(ts.createSourceFile('x.ts', code, ts.ScriptTarget.Latest, true));
}

describe('the auth path finder tells a value from a type member', () => {
  it.each([
    ['a string literal', "const url = '/auth/v1/token';"],
    ['a template literal', 'const url = `${base}/auth/v1/token`;'],
    ['a template literal with no substitution', 'const url = `/auth/v1/token`;'],
  ])('finds the path in %s', (_label, code) => {
    expect(holds(code)).toBe(true);
  });

  it('does not find it in the name of an interface member, which only describes the server', () => {
    expect(holds("interface paths { '/auth/v1/token': { post: never } }")).toBe(false);
  });
});

describe('sanity: this suite is actually scanning the real slice', () => {
  it('finds source files under apps/expo/src/shared/auth, so a broken walk cannot pass by finding nothing', () => {
    expect(listSourceFiles(AUTH_DIR).length).toBeGreaterThan(0);
  });
});

describe('architecture: the auth server is addressed from one file', () => {
  it('only auth/adapters/http/auth/api/wire.ts and create.ts hold the /auth/v1 path as a value, since a type member named by it addresses nothing', () => {
    const namers = listSourceFiles(SRC_ROOT)
      .filter((file) => holdsAuthPathAsValue(parseSource(file)))
      .map((file) => path.relative(SRC_ROOT, file))
      .sort();

    expect(namers).toEqual([
      path.join('shared', 'auth', 'adapters', 'http', 'auth', 'api', 'create.ts'),
      path.join('shared', 'auth', 'adapters', 'http', 'auth', 'api', 'wire.ts'),
    ]);
  });
});

describe('architecture: shared/auth clears other slices through the sign-out registry, never by hand', () => {
  const SLICE_OWNED_RESETS = ['useDownloadStore', 'useTrackStatusStore', 'clearOutbox'];

  it('no file in shared/auth names a reset another slice registers for itself', () => {
    const offenders = listSourceFiles(AUTH_DIR)
      .map((file) => ({ file, source: fs.readFileSync(file, 'utf8') }))
      .flatMap(({ file, source }) =>
        SLICE_OWNED_RESETS.filter((reset) => source.includes(reset)).map(
          (reset) => `${path.basename(file)}: ${reset}`,
        ),
      );

    expect(offenders).toEqual([]);
  });
});

describe('no console.log in shared/auth', () => {
  it('no file in the slice calls console.log', () => {
    const offenders = listSourceFiles(AUTH_DIR)
      .filter((file) => CONSOLE_LOG_CALL.test(fs.readFileSync(file, 'utf8')))
      .map((file) => path.basename(file));

    expect(offenders).toEqual([]);
  });
});

describe('security: no file in shared/auth reaches for AsyncStorage', () => {
  it('no file imports @react-native-async-storage/async-storage or references the AsyncStorage identifier', () => {
    const offenders = listSourceFiles(AUTH_DIR)
      .filter((file) => ASYNC_STORAGE_REFERENCE.test(fs.readFileSync(file, 'utf8')))
      .map((file) => path.basename(file));

    expect(offenders).toEqual([]);
  });
});

describe('security: the slice never decodes or inspects the access token', () => {
  it('no file calls atob, a jwt-decode helper, or slices a token on its dot separators', () => {
    const offenders = listSourceFiles(AUTH_DIR)
      .filter((file) => TOKEN_INSPECTION.test(fs.readFileSync(file, 'utf8')))
      .map((file) => path.basename(file));

    expect(offenders).toEqual([]);
  });
});
