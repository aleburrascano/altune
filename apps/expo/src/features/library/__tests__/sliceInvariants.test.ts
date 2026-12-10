import * as fs from 'node:fs';
import * as path from 'node:path';

const SRC_ROOT = path.join(__dirname, '..', '..', '..');
const SLICE_DIR = path.join(SRC_ROOT, 'features', 'library');
if (!fs.existsSync(SLICE_DIR)) {
  throw new Error(`expected ${SRC_ROOT} to be apps/expo/src — anchor is __dirname, not the cwd`);
}
const SLICE_FILES = [
  'adapters/http/playlistsHttp.ts',
  'ports/playlistsPorts.ts',
  'view/add/Sheet.tsx',
  'view/CreatePlaylistModal.tsx',
  'view/playlists/Provider.tsx',
  'view/playlist/mutations.ts',
  'view/playlist/useMutations.ts',
  'view/useSingleFlightAction.ts',
];
const TS_SOURCE_FILE = /\.tsx?$/;
const AS_KEYWORD_SEPARATOR = /\s+as\s+/;
const EXPORT_FUNCTION_NAME = /export function (\w+)/g;
const EXPORT_CONST_NAME = /export const (\w+)/g;
const SINGULAR_TRACK_ID_WORD = /\btrackId\b/g;
const INLINE_QUERY_KEY_ARRAY = /queryKey:\s*\[/;
const FEATURES_PATH = /(^|\/)features(\/|$)/;
const FEATURE_LIBRARY_DEEP_PATH = /(^|\/)features\/library\/[^'"]+$/;
const FEATURES_ROOT = path.join(SRC_ROOT, 'features');
const APP_ROOT = path.join(SRC_ROOT, 'app');

function listSourceFiles(dir: string): string[] {
  const files: string[] = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    if (entry.name === '__tests__' || entry.name === 'node_modules') continue;
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      files.push(...listSourceFiles(full));
    } else if (TS_SOURCE_FILE.test(entry.name) && !entry.name.endsWith('.d.ts')) {
      files.push(full);
    }
  }
  return files;
}

function sliceSourceFiles(): string[] {
  return SLICE_FILES.map((file) => path.join(SLICE_DIR, file));
}

interface SourceFile {
  file: string;
  source: string;
}

function readAll(files: string[]): SourceFile[] {
  return files.map((file) => ({ file, source: fs.readFileSync(file, 'utf8') }));
}

const MEMBERSHIP_WRITE = /(add|remove)/i;
const SINGULAR_TRACK = /Track(?!s)/;
const IMPORT_STATEMENT = /import\s+(type\s+)?[^;\n]*?from\s+['"]([^'"]+)['"]/g;

function importSpecifiers(source: string, includeTypeOnly: boolean): string[] {
  const specs: string[] = [];
  for (const match of source.matchAll(IMPORT_STATEMENT)) {
    const [, isTypeOnly, spec] = match;
    if (isTypeOnly && !includeTypeOnly) continue;
    specs.push(spec!);
  }
  return specs;
}

function namedValueImportsFrom(source: string, moduleSpecifier: string): string[] {
  const names: string[] = [];
  const re = new RegExp(
    `import\\s+(type\\s+)?\\{([^}]*)\\}\\s+from\\s+['"]${moduleSpecifier}['"]`,
    'g',
  );
  for (const match of source.matchAll(re)) {
    if (match[1]) continue;
    for (const raw of match[2]!.split(',')) {
      const name = raw.trim().split(AS_KEYWORD_SEPARATOR)[0]!.trim();
      if (name) names.push(name);
    }
  }
  return names;
}

function importsApiClientPlaylists(source: string): boolean {
  return importSpecifiers(source, false).includes('@shared/apiClient/adapters/playlists');
}

function exportedFunctionNames(source: string): string[] {
  const names: string[] = [];
  for (const match of source.matchAll(EXPORT_FUNCTION_NAME)) names.push(match[1]!);
  for (const match of source.matchAll(EXPORT_CONST_NAME)) names.push(match[1]!);
  return names;
}

describe('sanity: this suite is actually scanning the real slice', () => {
  it('finds every playlist file under apps/expo/src/features/library, so a renamed file cannot pass by being skipped', () => {
    expect(sliceSourceFiles().filter((file) => !fs.existsSync(file))).toEqual([]);
  });
});

describe('rule 1 — every membership write is a batch, never a singular-track hook', () => {
  const mutationsSource = fs.readFileSync(
    path.join(SLICE_DIR, 'view', 'playlist', 'mutations.ts'),
    'utf8',
  );
  const hookNames = exportedFunctionNames(mutationsSource);

  function singularMembershipHooks(names: string[]): string[] {
    return names.filter((name) => MEMBERSHIP_WRITE.test(name) && SINGULAR_TRACK.test(name));
  }

  it('mutations.ts exports the membership hooks (sanity: the scan actually found them)', () => {
    expect(hookNames).toEqual(
      expect.arrayContaining(['addTracksMutation', 'removeTracksMutation']),
    );
  });

  it('no exported hook is a singular-track membership variant', () => {
    expect(singularMembershipHooks(hookNames)).toEqual([]);
  });

  it('the singular-variant filter fires on a hook shaped like useAddTrackToPlaylist, and leaves the batch hooks alone', () => {
    expect(
      singularMembershipHooks([
        'useAddTrackToPlaylist',
        'useRemoveTrackFromPlaylist',
        'useAddTracksToPlaylist',
        'useRemoveTracksFromPlaylist',
        'useCreatePlaylist',
      ]),
    ).toEqual(['useAddTrackToPlaylist', 'useRemoveTrackFromPlaylist']);
  });

  it('mutations.ts never types a membership write with a bare singular track id (trackId, not trackIds)', () => {
    expect(mutationsSource.match(SINGULAR_TRACK_ID_WORD)).toBeNull();
  });

  it('the singular-trackId check fires on a fixture that reintroduces one', () => {
    const withSingular = 'type AddTrackVariables = { playlistId: string; trackId: string };';
    expect(withSingular.match(SINGULAR_TRACK_ID_WORD)).toEqual(['trackId']);
  });
});

describe('rule 2 — cache keys come from playlistKeys, never a retyped literal', () => {
  const sliceFiles = readAll(sliceSourceFiles());
  const KEY_LITERAL = /\[\s*['"]playlists?['"]/;

  it('scanned at least one slice source file (sanity)', () => {
    expect(sliceFiles.length).toBeGreaterThan(0);
  });

  it('no slice file hand-writes a playlist cache-key array literal', () => {
    const offenders = sliceFiles
      .filter(({ source }) => KEY_LITERAL.test(source))
      .map(({ file }) => path.basename(file));
    expect(offenders).toEqual([]);
  });

  it('the literal-key detector fires on ["playlists"] and ["playlist", id] shaped fixtures, not on a playlistKeys reference', () => {
    expect(KEY_LITERAL.test("const key = ['playlists'];")).toBe(true);
    expect(KEY_LITERAL.test('const key = ["playlist", id];')).toBe(true);
    expect(KEY_LITERAL.test('queryKey: playlistKeys.list')).toBe(false);
  });

  it('every react-query queryKey in the slice resolves through playlistKeys, never an inline array', () => {
    const offenders = sliceFiles
      .filter(({ source }) => INLINE_QUERY_KEY_ARRAY.test(source))
      .map(({ file }) => path.basename(file));
    expect(offenders).toEqual([]);
  });

  it('the inline-queryKey detector fires on queryKey: [literal]', () => {
    expect(INLINE_QUERY_KEY_ARRAY.test("queryKey: ['playlists']")).toBe(true);
    expect(INLINE_QUERY_KEY_ARRAY.test('queryKey: playlistKeys.list')).toBe(false);
  });
});

describe('rule 3 — no playlist file imports another feature module', () => {
  const sliceFiles = readAll(sliceSourceFiles());

  function featureImportViolations(source: string): string[] {
    return importSpecifiers(source, true)
      .filter((spec) => !spec.startsWith('@features/library/'))
      .filter((spec) => spec.startsWith('@features/') || FEATURES_PATH.test(spec));
  }

  it('scanned at least one slice source file (sanity)', () => {
    expect(sliceFiles.length).toBeGreaterThan(0);
  });

  it('no slice file imports from @features or reaches a feature by relative path', () => {
    const offenders = sliceFiles
      .map(({ file, source }) => ({
        file: path.basename(file),
        violations: featureImportViolations(source),
      }))
      .filter(({ violations }) => violations.length > 0);
    expect(offenders).toEqual([]);
  });

  it('the feature-import detector fires on the alias form, the relative form, and even a type-only import', () => {
    expect(featureImportViolations("import { X } from '@features/search';")).toEqual([
      '@features/search',
    ]);
    expect(featureImportViolations("import { X } from '../../features/search/hooks';")).toEqual([
      '../../features/search/hooks',
    ]);
    expect(featureImportViolations("import type { X } from '@features/search';")).toEqual([
      '@features/search',
    ]);
    expect(featureImportViolations("import { X } from '@features/library/core/x';")).toEqual([]);
    expect(featureImportViolations("import { X } from '@shared/query/queryKeys';")).toEqual([]);
  });
});

describe('rule 4 — components never call playlist write functions directly; only mutations.ts does', () => {
  const WRITE_FUNCTIONS = [
    'createPlaylist',
    'addTracksToPlaylist',
    'removeTracksFromPlaylist',
    'renamePlaylist',
    'deletePlaylist',
  ];
  const componentFiles = sliceSourceFiles().filter((file) => file.endsWith('.tsx'));

  it('found the slice component files (sanity)', () => {
    expect(componentFiles.length).toBeGreaterThan(0);
  });

  it('no component imports a playlist writer from @shared/apiClient/adapters/playlists', () => {
    const offenders = componentFiles
      .map((file) => ({
        file: path.basename(file),
        writers: namedValueImportsFrom(
          fs.readFileSync(file, 'utf8'),
          '@shared/apiClient/adapters/playlists',
        ).filter((name) => WRITE_FUNCTIONS.includes(name)),
      }))
      .filter(({ writers }) => writers.length > 0);
    expect(offenders).toEqual([]);
  });

  it('no slice file outside adapters/ value-imports from @shared/apiClient/adapters/playlists', () => {
    const offenders = sliceSourceFiles()
      .filter((file) => !file.includes(`${path.sep}adapters${path.sep}`))
      .filter((file) => importsApiClientPlaylists(fs.readFileSync(file, 'utf8')))
      .map((file) => path.basename(file));
    expect(offenders).toEqual([]);
  });

  it('the apiClient detector flags a value import and allows a type-only import from apiClient/types', () => {
    expect(
      importsApiClientPlaylists(
        "import { getPlaylists } from '@shared/apiClient/adapters/playlists';",
      ),
    ).toBe(true);
    expect(
      importsApiClientPlaylists("import type { PlaylistResponse } from '@shared/catalog';"),
    ).toBe(false);
  });

  it('the writer-import detector fires when a component imports createPlaylist directly', () => {
    const violating =
      "import { createPlaylist, getPlaylists } from '@shared/apiClient/adapters/playlists';";
    expect(
      namedValueImportsFrom(violating, '@shared/apiClient/adapters/playlists').filter((name) =>
        WRITE_FUNCTIONS.includes(name),
      ),
    ).toEqual(['createPlaylist']);
  });
});

describe('rule 5 — the barrel is the public surface', () => {
  function outsideSlice(file: string): boolean {
    return !file.startsWith(`${SLICE_DIR}${path.sep}`);
  }

  function deepImportViolations(source: string): string[] {
    return importSpecifiers(source, true).filter(
      (spec) => spec.startsWith('@features/library/') || FEATURE_LIBRARY_DEEP_PATH.test(spec),
    );
  }

  it('found consumer files to scan across features and app (sanity)', () => {
    const consumerFiles = [...listSourceFiles(FEATURES_ROOT), ...listSourceFiles(APP_ROOT)].filter(
      outsideSlice,
    );
    expect(consumerFiles.length).toBeGreaterThan(0);
  });

  it('no file under src/features or src/app reaches into a slice file directly — every consumer imports from @features/library itself', () => {
    const consumerFiles = [...listSourceFiles(FEATURES_ROOT), ...listSourceFiles(APP_ROOT)].filter(
      outsideSlice,
    );
    const offenders: string[] = [];
    for (const file of consumerFiles) {
      const source = fs.readFileSync(file, 'utf8');
      for (const spec of deepImportViolations(source)) {
        offenders.push(`${path.relative(SRC_ROOT, file)}: ${spec}`);
      }
    }
    expect(offenders).toEqual([]);
  });

  it('the deep-import detector fires on @features/library/view/playlist/useMutations and a relative equivalent, not on the bare barrel specifier', () => {
    expect(
      deepImportViolations(
        "import { useCreatePlaylist } from '@features/library/view/playlist/useMutations';",
      ),
    ).toEqual(['@features/library/view/playlist/useMutations']);
    expect(
      deepImportViolations(
        "import { useCreatePlaylist } from '../../../features/library/view/playlist/useMutations';",
      ),
    ).toEqual(['../../../features/library/view/playlist/useMutations']);
    expect(deepImportViolations("import { AddToPlaylistSheet } from '@features/library';")).toEqual(
      [],
    );
  });
});
