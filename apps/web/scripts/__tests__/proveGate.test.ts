import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { GATES, type Gate, problemsWith, type Workspace } from '#scripts/proveGate';

const PROOF_COMMAND = /npm run prove -- ([a-z0-9.]+)/g;

const GATE: Gate = {
  command: ['gate'],
  plant: { 'src/planted.ts': 'broken' },
  names: 'planted.ts',
};

interface Replies {
  readonly clean: boolean;
  readonly broken: boolean;
  readonly output: string;
}

function workspaceWith({ clean, broken, output }: Replies) {
  const files = new Set<string>();
  const workspace: Workspace = {
    run: () => (files.size === 0 ? { passed: clean, output } : { passed: broken, output }),
    add: (added) => {
      for (const file of Object.keys(added)) files.add(file);
    },
    remove: (removed) => {
      for (const file of Object.keys(removed)) files.delete(file);
    },
  };
  return { workspace, files };
}

describe('proving a gate', () => {
  it('accepts a gate that passes on the app and names the planted break', () => {
    const { workspace, files } = workspaceWith({
      clean: true,
      broken: false,
      output: 'src/planted.ts is wrong',
    });

    expect(problemsWith(GATE, workspace)).toEqual([]);
    expect([...files]).toEqual([]);
  });

  it('refuses a gate that already fails', () => {
    const { workspace } = workspaceWith({ clean: false, broken: false, output: 'old mess' });

    expect(problemsWith(GATE, workspace)).toEqual(['fails before anything is planted:\nold mess']);
  });

  it('refuses a gate that misses the planted break', () => {
    const { workspace, files } = workspaceWith({ clean: true, broken: true, output: '' });

    expect(problemsWith(GATE, workspace)).toEqual([
      'passes with a break planted, so it checks nothing',
    ]);
    expect([...files]).toEqual([]);
  });

  it('refuses a gate that fails for another reason', () => {
    const { workspace } = workspaceWith({ clean: true, broken: false, output: 'tool crashed' });

    expect(problemsWith(GATE, workspace)).toEqual([
      'fails for another reason than the planted break:\ntool crashed',
    ]);
  });
});

describe('review-checks.json', () => {
  it('runs the proof of every gate, so the review skips only what is proven', () => {
    const listed = readFileSync(new URL('../../review-checks.json', import.meta.url), 'utf8');
    const proofs = [...listed.matchAll(PROOF_COMMAND)].map(([, id]) => id);

    expect(proofs.sort()).toEqual(Object.keys(GATES).sort());
  });
});
