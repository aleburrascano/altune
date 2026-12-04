import { describe, test } from 'node:test';
import assert from 'node:assert/strict';
import { addedLinesSince } from '../changed-lines.mjs';

const keepAll = () => true;

function gitReturning(plain, detected = plain) {
  return (args) => (args.includes('--diff-filter=ACMR') ? detected : plain);
}

const patch = (file, hunk) => `diff --git a/${file} b/${file}\n--- a/${file}\n+++ b/${file}\n${hunk}\n`;

describe('addedLinesSince', () => {
  test('numbers the added lines of each hunk', () => {
    const diff = patch('client/src/a.ts', '@@ -3,0 +4,2 @@\n+one\n+two');
    const lines = addedLinesSince(gitReturning(diff), 'base', 'client/', keepAll);
    assert.deepEqual([...lines.get('src/a.ts')], [4, 5]);
  });

  test('skips a line that only moved', () => {
    const diff = patch('client/src/a.ts', '@@ -1,1 +1,1 @@\n-moved line\n+moved line');
    const lines = addedLinesSince(gitReturning(diff), 'base', 'client/', keepAll);
    assert.deepEqual([...lines.get('src/a.ts')], []);
  });

  test('drops files the filter rejects', () => {
    const diff = patch('docs/a.md', '@@ -0,0 +1,1 @@\n+text');
    const lines = addedLinesSince(gitReturning(diff), 'base', 'client/', (file) => file.startsWith('client/'));
    assert.equal(lines.size, 0);
  });

  test('asks git for the same diff with rename and copy detection', () => {
    const calls = [];
    addedLinesSince((args) => (calls.push(args), ''), 'base', 'client/', keepAll);
    assert.ok(calls.every((args) => args.includes('--find-copies-harder')));
  });
});
