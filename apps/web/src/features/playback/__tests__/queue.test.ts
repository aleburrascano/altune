import { readFileSync, readdirSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { fieldsOf, flagOf, listOf, numberOf, oneOf, textOf, textOrNull } from '@shared/apiClient';
import {
  advance,
  enqueue,
  jumpTo,
  loadQueue,
  moveEntry,
  playNext,
  removeEntry,
  shuffleQueue,
  skipNext,
  skipPrevious,
  unshuffleQueue,
} from '@features/playback/core/queue';
import type { QueueState, QueueStep, RepeatMode } from '@features/playback/core/queue';

const CASES_DIRECTORY = `${resolve(process.cwd(), '../../packages/test-cases/playback')}/`;
const REPEAT_MODES: readonly RepeatMode[] = ['off', 'all', 'one'];

interface QueueCase {
  readonly name: string;
  readonly state: QueueState;
  readonly op: string;
  readonly args: Readonly<Record<string, unknown>>;
  readonly expected: QueueState;
  readonly expectedPlay: string | null | undefined;
}

function keysOf(value: unknown, at: string): string[] {
  return listOf(value, at, textOf);
}

function stateOf(value: unknown, at: string): QueueState {
  const fields = fieldsOf(value, at);
  return {
    order: keysOf(fields['order'], `${at}.order`),
    natural: keysOf(fields['natural'], `${at}.natural`),
    current: numberOf(fields['current'], `${at}.current`),
    repeat: oneOf(fields['repeat'], REPEAT_MODES, 'off'),
    shuffled: flagOf(fields['shuffled'], `${at}.shuffled`),
  };
}

function playOf(expect: Readonly<Record<string, unknown>>): string | null | undefined {
  return 'play' in expect ? textOrNull(expect['play'], 'expect.play') : undefined;
}

function caseOf(value: unknown, at: string): QueueCase {
  const fields = fieldsOf(value, at);
  const expect = fieldsOf(fields['expect'], `${at}.expect`);
  return {
    name: textOf(fields['name'], `${at}.name`),
    state: stateOf(fields['state'], `${at}.state`),
    op: textOf(fields['op'], `${at}.op`),
    args: fieldsOf(fields['args'], `${at}.args`),
    expected: stateOf(expect['state'], `${at}.expect.state`),
    expectedPlay: playOf(expect),
  };
}

function casesIn(file: string): QueueCase[] {
  const parsed: unknown = JSON.parse(readFileSync(`${CASES_DIRECTORY}${file}`, 'utf8'));
  return listOf(fieldsOf(parsed, file)['cases'], `${file}.cases`, caseOf);
}

interface CaseOutcome {
  readonly state: QueueState;
  readonly play: string | null | undefined;
}

type Args = Readonly<Record<string, unknown>>;

function numberArg(args: Args, name: string): number {
  return numberOf(args[name], name);
}

function textArg(args: Args, name: string): string {
  return textOf(args[name], name);
}

function changed(state: QueueState): CaseOutcome {
  return { state, play: undefined };
}

function run(test: QueueCase): CaseOutcome | QueueStep {
  const { state, args } = test;
  switch (test.op) {
    case 'load':
      return changed(loadQueue(state, keysOf(args['keys'], 'keys'), numberArg(args, 'start')));
    case 'shuffle':
      return changed(shuffleQueue(state, numberArg(args, 'seed')));
    case 'unshuffle':
      return changed(unshuffleQueue(state));
    case 'move':
      return changed(moveEntry(state, numberArg(args, 'from'), numberArg(args, 'to')));
    case 'remove':
      return changed(removeEntry(state, numberArg(args, 'index')));
    case 'playNext':
      return changed(playNext(state, textArg(args, 'key')));
    case 'enqueue':
      return changed(enqueue(state, textArg(args, 'key')));
    case 'skipNext':
      return skipNext(state);
    case 'advance':
      return advance(state);
    case 'skipPrevious':
      return skipPrevious(state);
    case 'jump':
      return jumpTo(state, numberArg(args, 'index'));
    default:
      throw new Error(`unknown op ${test.op}`);
  }
}

const SAVED_QUEUE_FILE = 'saved-queue.json';
const QUEUE_CASES: Readonly<Record<string, QueueCase[]>> = {
  'insert.json': casesIn('insert.json'),
  'navigation.json': casesIn('navigation.json'),
  'remove.json': casesIn('remove.json'),
  'reorder.json': casesIn('reorder.json'),
  'shuffle.json': casesIn('shuffle.json'),
};

describe('the shared playback queue cases', () => {
  it('run every queue case file in the folder, and the saved queue file sits beside them', () => {
    const inFolder = readdirSync(CASES_DIRECTORY).filter(
      (file) => file.endsWith('.json') && file !== SAVED_QUEUE_FILE,
    );

    expect(Object.keys(QUEUE_CASES).sort()).toEqual(inFolder.sort());
    expect(readdirSync(CASES_DIRECTORY).filter((file) => file === SAVED_QUEUE_FILE)).toEqual([
      SAVED_QUEUE_FILE,
    ]);
  });

  describe.each(Object.entries(QUEUE_CASES))('%s', (_file, cases) => {
    it.each(cases.map((test) => [test.name, test] as const))('%s', (_name, test) => {
      const outcome = run(test);

      expect(outcome.state).toEqual(test.expected);
      if (test.expectedPlay !== undefined) expect(outcome.play).toBe(test.expectedPlay);
    });
  });
});
