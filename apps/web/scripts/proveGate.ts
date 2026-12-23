import { execFileSync, spawnSync } from 'node:child_process';
import { cpSync, mkdirSync, mkdtempSync, rmSync, symlinkSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

export interface Gate {
  readonly command: readonly string[];
  readonly plant: Readonly<Record<string, string>>;
  readonly names: string;
}

interface RunOutcome {
  readonly passed: boolean;
  readonly output: string;
}

export type RunGate = (command: readonly string[]) => RunOutcome;

export interface Workspace {
  readonly run: RunGate;
  readonly add: (files: Readonly<Record<string, string>>) => void;
  readonly remove: (files: Readonly<Record<string, string>>) => void;
}

const FALLOW = 'node_modules/.bin/fallow';
const ESLINT = ['node_modules/.bin/eslint', '--max-warnings', '0'];
const BOUNDARIES = ['dead-code', '--boundary-violations', '-c'];
const REPEATED_LINES = 4;
const PLANTED = 'src/features/search/core/planted.ts';
const SHARED_PLANTED = 'src/shared/ui/core/planted.ts';
const OTHER_PLANTED = 'src/features/search/core/otherPlanted.ts';

const REPEATED_BODY = Array.from(
  { length: REPEATED_LINES },
  (_, line) => `  total = total * ${line} + first.length - second.indexOf('${line}');`,
).join('\n');

function repeatedFunction(name: string): string {
  return `export function ${name}(first: string, second: string): number {\n  let total = 0;\n${REPEATED_BODY}\n  return total;\n}\n`;
}

export const GATES: Readonly<Record<string, readonly Gate[]>> = {
  'design.1': [
    {
      command: [FALLOW, ...BOUNDARIES, 'fallow/modules.json'],
      plant: { [PLANTED]: "export { webUrlOrNull } from '@shared/ui/core/webUrl';\n" },
      names: 'planted.ts',
    },
  ],
  'design.2': [
    {
      command: [FALLOW, 'architecture', '--cycles'],
      plant: {
        [PLANTED]:
          "import { second } from '@features/search/core/otherPlanted';\nexport function first(): number {\n  return second();\n}\n",
        [OTHER_PLANTED]:
          "import { first } from '@features/search/core/planted';\nexport function second(): number {\n  return first();\n}\n",
      },
      names: 'lanted.ts',
    },
  ],
  'design.3': [
    {
      command: [FALLOW, ...BOUNDARIES, 'fallow/parts.json'],
      plant: { [PLANTED]: "export * from '@features/search/adapters/http/searchHttp';\n" },
      names: 'planted.ts',
    },
    {
      command: [FALLOW, ...BOUNDARIES, 'fallow/modules.json'],
      plant: { [SHARED_PLANTED]: "export { SEARCH_PATH } from '@features/search';\n" },
      names: 'planted.ts',
    },
    {
      command: [...ESLINT, 'src/features/search/core'],
      plant: { [PLANTED]: "export { createAuthStorage } from '@shared/auth';\n" },
      names: 'core/ imports no adapter',
    },
  ],
  'design.5': [
    {
      command: [FALLOW, 'dead-code', '--fail-on-issues'],
      plant: {
        'src/features/planted/index.ts': "export { used } from './core/planted';\n",
        'src/features/planted/core/planted.ts':
          'export const used = 1;\nexport const unusedByAll = 2;\n',
      },
      names: 'unusedByAll',
    },
    {
      command: [FALLOW, 'dead-code', '--fail-on-issues'],
      plant: { [PLANTED]: 'export const inUnusedFile = 1;\n' },
      names: 'planted.ts',
    },
  ],
  'design.8': [
    {
      command: [...ESLINT, 'src/features/search/core'],
      plant: {
        [PLANTED]:
          "export type Side = 'left' | 'right';\nexport function nameOf(side: Side): string {\n  switch (side) {\n    case 'left':\n      return 'Left';\n  }\n  return '';\n}\n",
      },
      names: 'switch-exhaustiveness-check',
    },
  ],
  'design.9': [
    {
      command: [FALLOW, 'dupes', '--threshold', '0.0001'],
      plant: {
        [PLANTED]: repeatedFunction('first'),
        [SHARED_PLANTED]: repeatedFunction('second'),
      },
      names: 'lanted.ts',
    },
  ],
  capabilities: [
    {
      command: [...ESLINT, 'src/features/search/core'],
      plant: { [PLANTED]: "import 'planted-package';\n" },
      names: "'planted-package' is new",
    },
    {
      command: [...ESLINT, 'src/features/search/core'],
      plant: { [PLANTED]: 'export const store = indexedDB;\n' },
      names: "'indexedDB' is new",
    },
    {
      command: [...ESLINT, 'src/features/search/core'],
      plant: {
        [PLANTED]:
          'export function voices(page: Window): unknown {\n  return page.speechSynthesis;\n}\n',
      },
      names: "'speechSynthesis' is new",
    },
    {
      command: [...ESLINT, 'src/features/search/core'],
      plant: {
        [PLANTED]:
          'export function later(run: () => void): unknown {\n  return setTimeout(run, 1);\n}\n',
      },
      names: "'setTimeout' is used only in",
    },
    {
      command: [...ESLINT, 'src/features/search/core'],
      plant: { [PLANTED]: "export const again = '/v1/tracks/{trackId}/retry';\n" },
      names: 'Retry a download through the DownloadsPort',
    },
  ],
};

export function problemsWith(gate: Gate, workspace: Workspace): readonly string[] {
  const clean = workspace.run(gate.command);
  if (!clean.passed) return [`fails before anything is planted:\n${clean.output}`];
  workspace.add(gate.plant);
  try {
    const broken = workspace.run(gate.command);
    if (broken.passed) return ['passes with a break planted, so it checks nothing'];
    if (!broken.output.includes(gate.names)) {
      return [`fails for another reason than the planted break:\n${broken.output}`];
    }
    return [];
  } finally {
    workspace.remove(gate.plant);
  }
}

const COPIED = [
  'src',
  'testing',
  'scripts',
  'eslint',
  'fallow',
  '.fallowrc.json',
  'eslint.config.js',
  'index.html',
  'package.json',
  'stryker.config.json',
  'tsconfig.json',
  'vite.config.ts',
];
const OPENAPI = '../api/openapi.json';
const OUTPUT_LIMIT_BYTES = 67_108_864;
const BAD_USAGE = 2;
const FIRST_ARGUMENT = 2;

function copyOf(app: string, top: string): Workspace {
  const folder = join(top, 'apps/web');
  cpSync(join(app, OPENAPI), join(folder, OPENAPI));
  for (const entry of COPIED) cpSync(join(app, entry), join(folder, entry), { recursive: true });
  symlinkSync(join(app, 'node_modules'), join(folder, 'node_modules'));
  execFileSync('git', ['init', '-q'], { cwd: folder });
  return {
    run([program = '', ...args]) {
      const ran = spawnSync(program, args, {
        cwd: folder,
        encoding: 'utf8',
        maxBuffer: OUTPUT_LIMIT_BYTES,
      });
      if (ran.error) throw ran.error;
      return { passed: ran.status === 0, output: `${ran.stdout}${ran.stderr}` };
    },
    add(files) {
      for (const [file, text] of Object.entries(files)) {
        mkdirSync(dirname(join(folder, file)), { recursive: true });
        writeFileSync(join(folder, file), text);
      }
    },
    remove(files) {
      for (const file of Object.keys(files)) rmSync(join(folder, file));
    },
  };
}

function main(wanted: readonly string[]): number {
  const unknown = wanted.filter((id) => !Object.hasOwn(GATES, id));
  if (unknown.length > 0) {
    console.error(
      `usage: proveGate.ts [gate...]   each gate passes on the app and fails on a planted break\nunknown: ${unknown.join(', ')}. Known: ${Object.keys(GATES).join(', ')}`,
    );
    return BAD_USAGE;
  }
  const folder = mkdtempSync(join(tmpdir(), 'web-gates-'));
  try {
    const workspace = copyOf(fileURLToPath(new URL('..', import.meta.url)), folder);
    let failed = 0;
    for (const [id, gates] of Object.entries(GATES)) {
      if (wanted.length > 0 && !wanted.includes(id)) continue;
      const problems = gates.flatMap((gate) => problemsWith(gate, workspace));
      console.log(`${problems.length === 0 ? 'proven' : 'FAILED'} ${id}`);
      for (const problem of problems) console.log(`  ${problem}`);
      failed += problems.length;
    }
    return failed === 0 ? 0 : 1;
  } finally {
    rmSync(folder, { recursive: true, force: true });
  }
}

if (import.meta.main) process.exitCode = main(process.argv.slice(FIRST_ARGUMENT));
