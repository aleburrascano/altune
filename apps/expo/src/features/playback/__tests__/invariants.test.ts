import * as fs from 'fs';
import * as os from 'os';
import * as path from 'path';

const SRC_DIR = path.resolve(__dirname, '..', '..', '..');
const QUEUE_DIR = path.resolve(__dirname, '..');
const QUEUE_OWNED_FILES = [
  'core/queue/order.ts',
  'core/queue/state.ts',
  'core/queue/store.ts',
  'ports/queuePorts.ts',
  'view/queue/Provider.tsx',
  'view/queue/usePlayback.ts',
].map((file) => path.join(QUEUE_DIR, file));
const ALLOWED_QUEUE_STORE_BUILDERS = [
  path.join(SRC_DIR, 'features', 'playback'),
  path.join(SRC_DIR, 'mobile'),
];

const ACQUISITION_READY_LITERAL = /['"]ready['"]/;
const TYPESCRIPT_SOURCE_FILE = /\.(ts|tsx)$/;
const QUEUE_STORE_BUILD = /\bcreateQueueStore\(/;
const MODULE_LEVEL_QUEUE_STORE =
  /^(?:export\s+)?(?:const|let|var)\s+\w+\s*(?::[^=]+)?=\s*createQueueStore\(/m;

function listSourceFiles(dir: string): string[] {
  return fs.readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    if (entry.name === '__tests__' || entry.name === 'node_modules') return [];
    const fullPath = path.join(dir, entry.name);
    if (entry.isDirectory()) return listSourceFiles(fullPath);
    if (!TYPESCRIPT_SOURCE_FILE.test(entry.name)) return [];
    return [fullPath];
  });
}

function findAcquisitionReadyCheckers(dir: string): string[] {
  return listSourceFiles(dir).filter((file) =>
    ACQUISITION_READY_LITERAL.test(fs.readFileSync(file, 'utf8')),
  );
}

function findQueueStoreBuilders(dir: string): string[] {
  return listSourceFiles(dir).filter((file) =>
    QUEUE_STORE_BUILD.test(fs.readFileSync(file, 'utf8')),
  );
}

function findModuleLevelQueueStores(dir: string): string[] {
  return listSourceFiles(dir).filter((file) =>
    MODULE_LEVEL_QUEUE_STORE.test(fs.readFileSync(file, 'utf8')),
  );
}

function isUnderAnAllowedDir(file: string, allowedDirs: string[]): boolean {
  return allowedDirs.some((allowed) => file.startsWith(allowed + path.sep));
}

function withTempFixtureDir(build: (dir: string) => void, run: (dir: string) => void): void {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'queue-invariant-'));
  try {
    build(dir);
    run(dir);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
}

describe('the queue never checks playability itself', () => {
  it('finds no file in features/playback comparing an acquisition status against the ready literal', () => {
    expect(QUEUE_OWNED_FILES.filter((file) => !fs.existsSync(file))).toEqual([]);

    const offenders = findAcquisitionReadyCheckers(QUEUE_DIR).filter((file) =>
      QUEUE_OWNED_FILES.includes(file),
    );

    expect(offenders).toEqual([]);
  });

  it.each([
    ['a direct comparison', "export const gate = (s: string) => s === 'ready';\n"],
    ['a negated comparison', "export const gate = (s: string) => s !== 'ready';\n"],
    ['the literal on the left', "export const gate = (s: string) => 'ready' === s;\n"],
    ['double quotes', 'export const gate = (s: string) => s === "ready";\n'],
    [
      'a renamed destructured binding',
      'export const gate = (t: { acquisition_status: string }) => {\n' +
        '  const { acquisition_status: s } = t;\n' +
        "  return s === 'ready';\n" +
        '};\n',
    ],
  ])('flags a fixture file expressing playability as %s', (_spelling, source) => {
    withTempFixtureDir(
      (dir) => {
        fs.writeFileSync(path.join(dir, 'sneakyGate.ts'), source);
      },
      (dir) => {
        const offenders = findAcquisitionReadyCheckers(dir);

        expect(offenders).toEqual([path.join(dir, 'sneakyGate.ts')]);
      },
    );
  });
});

describe('the queue store is built once, by mobile', () => {
  it('finds no createQueueStore call outside features/playback and mobile', () => {
    const offenders = findQueueStoreBuilders(SRC_DIR).filter(
      (file) => !isUnderAnAllowedDir(file, ALLOWED_QUEUE_STORE_BUILDERS),
    );

    expect(offenders).toEqual([]);
  });

  it('flags a fixture file outside mobile that builds its own store, proving the scan is not vacuous', () => {
    withTempFixtureDir(
      (dir) => {
        fs.writeFileSync(
          path.join(dir, 'RogueScreen.tsx'),
          "import { createQueueStore } from '@features/playback';\n" +
            'export const RogueScreen = () => createQueueStore({ random: Math.random });\n',
        );
      },
      (dir) => {
        const offenders = findQueueStoreBuilders(dir).filter(
          (file) => !isUnderAnAllowedDir(file, ALLOWED_QUEUE_STORE_BUILDERS),
        );

        expect(offenders).toEqual([path.join(dir, 'RogueScreen.tsx')]);
      },
    );
  });

  it('finds no module-level queue store in any feature', () => {
    expect(findModuleLevelQueueStores(path.join(SRC_DIR, 'features'))).toEqual([]);
  });

  it('flags a fixture file that holds a queue store at module level, proving the scan is not vacuous', () => {
    withTempFixtureDir(
      (dir) => {
        fs.writeFileSync(
          path.join(dir, 'singleton.ts'),
          "import { createQueueStore } from '@features/playback';\n" +
            'export const queueSingleton = createQueueStore({ random: () => 0 });\n',
        );
      },
      (dir) => {
        expect(findModuleLevelQueueStores(dir)).toEqual([path.join(dir, 'singleton.ts')]);
      },
    );
  });
});
