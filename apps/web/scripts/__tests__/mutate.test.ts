import { describe, expect, it } from 'vitest';
import { resultFileFor, strykerArgs } from '#scripts/mutate';

const FILES = 'src/a.ts,src/b.ts';
const RESULT_FILE_PATTERN = /^coverage\/stryker-incremental-[0-9a-f]{12}\.json$/;

describe('strykerArgs', () => {
  it('runs every mutant by default, and saves the result for a later rerun', () => {
    expect(strykerArgs([FILES])).toEqual([
      'run',
      '--incremental',
      '--incrementalFile',
      resultFileFor(FILES),
      '--force',
      '--mutate',
      FILES,
    ]);
  });

  it('reuses the saved result only when asked again', () => {
    expect(strykerArgs(['--again', FILES])).not.toContain('--force');
    expect(strykerArgs(['--again', FILES])).toContain(resultFileFor(FILES));
  });

  it('refuses no files, an empty list, a flag or more than one list', () => {
    expect(strykerArgs([])).toBeNull();
    expect(strykerArgs(['--again'])).toBeNull();
    expect(strykerArgs([''])).toBeNull();
    expect(strykerArgs(['--force'])).toBeNull();
    expect(strykerArgs([FILES, 'src/c.ts'])).toBeNull();
  });
});

describe('resultFileFor', () => {
  it('keeps one result per file list, so a run on one module never overwrites another', () => {
    expect(resultFileFor(FILES)).toBe(resultFileFor(FILES));
    expect(resultFileFor(FILES)).not.toBe(resultFileFor('src/c.ts'));
    expect(resultFileFor(FILES)).toMatch(RESULT_FILE_PATTERN);
  });
});
