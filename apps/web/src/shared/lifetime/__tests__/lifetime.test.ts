import { startLifetime } from '@shared/lifetime';
import fc from 'fast-check';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

type Key = 'first' | 'second';

type Step =
  | { readonly does: 'start'; readonly owner: 'a' | 'b'; readonly key: Key; readonly ms: number }
  | { readonly does: 'stop'; readonly owner: 'a' | 'b'; readonly key: Key }
  | { readonly does: 'end'; readonly owner: 'a' | 'b' }
  | { readonly does: 'wait'; readonly ms: number };

type Start = Extract<Step, { does: 'start' }>;

const WAIT_MS = 1000;
const JUST_BEFORE_MS = WAIT_MS - 1;
const LONGEST_MS = 5;
const MOST_STEPS = 40;

function ownerWriting(ran: string[]) {
  const life = startLifetime<Key>();
  return {
    life,
    start: (key: Key, writes: string = key) => {
      life.after(key, WAIT_MS, () => {
        ran.push(writes);
      });
    },
  };
}

const owner = fc.constantFrom('a' as const, 'b' as const);
const key = fc.constantFrom('first' as const, 'second' as const);
const ms = fc.integer({ min: 0, max: LONGEST_MS });
const anyStep: fc.Arbitrary<Step> = fc.oneof(
  fc.record({ does: fc.constant('start' as const), owner, key, ms }),
  fc.record({ does: fc.constant('stop' as const), owner, key }),
  fc.record({ does: fc.constant('end' as const), owner }),
  fc.record({ does: fc.constant('wait' as const), ms }),
);

function endsIt(step: Step, started: Start): boolean {
  if (step.does === 'wait' || step.owner !== started.owner) return false;
  return step.does === 'end' || step.key === started.key;
}

function shouldRun(started: Start, later: readonly Step[]): boolean {
  let waitedMs = 0;
  for (const step of later) {
    if (endsIt(step, started)) return false;
    if (step.does !== 'wait') continue;
    waitedMs += step.ms;
    if (waitedMs >= started.ms) return true;
  }
  return false;
}

describe('a lifetime ends everything its owner started, when that owner ends', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('runs what was started once its wait is over, and not a moment before', () => {
    const ran: string[] = [];
    ownerWriting(ran).start('first');

    vi.advanceTimersByTime(JUST_BEFORE_MS);
    expect(ran).toEqual([]);

    vi.advanceTimersByTime(1);
    expect(ran).toEqual(['first']);
  });

  it('runs nothing once its owner ended, and leaves no timer behind', () => {
    const ran: string[] = [];
    const { life, start } = ownerWriting(ran);
    start('first');
    start('second');

    life.end();
    expect(vi.getTimerCount()).toBe(0);

    vi.advanceTimersByTime(WAIT_MS);
    expect(ran).toEqual([]);
  });

  it('stops one thing early and lets the rest go on', () => {
    const ran: string[] = [];
    const { life, start } = ownerWriting(ran);
    start('first');
    start('second');

    life.stop('first');
    vi.advanceTimersByTime(WAIT_MS);

    expect(ran).toEqual(['second']);
  });

  it('holds one thing under each key, so starting another ends the one before', () => {
    const ran: string[] = [];
    const { start } = ownerWriting(ran);
    start('first', 'old');
    start('first', 'new');

    vi.advanceTimersByTime(WAIT_MS);

    expect(ran).toEqual(['new']);
  });

  it('says that a thing waits from its start until it runs', () => {
    const { life } = ownerWriting([]);
    const waits = [life.has('first')];
    life.after('first', WAIT_MS, () => {
      waits.push(life.has('first'));
    });
    waits.push(life.has('first'));

    vi.advanceTimersByTime(WAIT_MS);

    expect(waits).toEqual([false, true, false]);
  });

  it('says that nothing waits once it was stopped, or its owner ended', () => {
    const { life, start } = ownerWriting([]);
    start('first');
    start('second');

    life.stop('first');
    expect([life.has('first'), life.has('second')]).toEqual([false, true]);

    life.end();
    expect(life.has('second')).toBe(false);
  });

  it('can start again after it ended, for an owner that lives on for the next account', () => {
    const ran: string[] = [];
    const { life, start } = ownerWriting(ran);
    life.end();

    start('first');
    vi.advanceTimersByTime(WAIT_MS);

    expect(ran).toEqual(['first']);
  });

  it('never touches what another owner started under the same key', () => {
    const ran: string[] = [];
    const ending = ownerWriting(ran);
    const staying = ownerWriting(ran);
    ending.start('first', 'ending');
    staying.start('first', 'staying');

    ending.life.end();
    vi.advanceTimersByTime(WAIT_MS);

    expect(ran).toEqual(['staying']);
  });

  it('runs what no later step ended, and nothing else, in any order of steps', () => {
    fc.assert(
      fc.property(fc.array(anyStep, { maxLength: MOST_STEPS }), (steps) => {
        vi.clearAllTimers();
        const lives = { a: startLifetime<Key>(), b: startLifetime<Key>() };
        const ran = new Set<number>();
        steps.forEach((step, at) => {
          if (step.does === 'wait') vi.advanceTimersByTime(step.ms);
          else if (step.does === 'end') lives[step.owner].end();
          else if (step.does === 'stop') lives[step.owner].stop(step.key);
          else {
            lives[step.owner].after(step.key, step.ms, () => {
              expect(ran.has(at)).toBe(false);
              ran.add(at);
            });
          }
        });

        const expected = [...steps.entries()]
          .filter(([at, step]) => step.does === 'start' && shouldRun(step, steps.slice(at + 1)))
          .map(([at]) => at);
        expect([...ran].sort((a, b) => a - b)).toEqual(expected);
      }),
    );
  });
});
