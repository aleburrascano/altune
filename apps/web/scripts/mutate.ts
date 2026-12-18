import { spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';

const FIRST_ARGUMENT = 2;
const KEY_LENGTH = 12;
const USAGE_EXIT = 2;
const NO_EXIT_CODE = 1;

export const USAGE = [
  'usage: npm run mutate -- <file,file,...>        every mutant, and saves the result',
  '       npm run mutate:again -- <file,file,...>  reuses the saved result of the same files',
  'mutate:again misses a change outside a test body, such as a helper, a fake or case data,',
  'so the result you keep comes from npm run mutate.',
].join('\n');

export function resultFileFor(files: string): string {
  const key = createHash('sha256').update(files).digest('hex').slice(0, KEY_LENGTH);
  return `coverage/stryker-incremental-${key}.json`;
}

export function strykerArgs(args: readonly string[]): string[] | null {
  const again = args[0] === '--again';
  const rest = again ? args.slice(1) : args;
  const files = rest[0];
  if (rest.length !== 1 || files === undefined || files === '' || files.startsWith('-')) {
    return null;
  }
  const saved = ['run', '--incremental', '--incrementalFile', resultFileFor(files)];
  const scope = ['--mutate', files];
  return again ? [...saved, ...scope] : [...saved, '--force', ...scope];
}

function main(args: readonly string[]): number {
  const stryker = strykerArgs(args);
  if (stryker === null) {
    console.error(USAGE);
    return USAGE_EXIT;
  }
  const run = spawnSync('stryker', stryker, { stdio: 'inherit' });
  if (run.error !== undefined) {
    console.error(`mutate: could not start stryker: ${run.error.message}. Run npm ci in apps/web.`);
  }
  return run.status ?? NO_EXIT_CODE;
}

if (import.meta.main) process.exitCode = main(process.argv.slice(FIRST_ARGUMENT));
