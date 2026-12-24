import type { LifecycleEvent, LifecycleState } from '@features/download/core/lifecycle';
import {
  EMPTY_LIFECYCLE,
  isRunningRow,
  isUnended,
  nextLifecycle,
  rowOf,
} from '@features/download/core/lifecycle';
import type { OwedAnswers, OwedEvent } from '@features/download/core/owedAnswers';
import {
  EMPTY_OWED,
  needsRound,
  nextOwed,
  nextQuestion,
} from '@features/download/core/owedAnswers';
import fc from 'fast-check';
import { describe, expect, it } from 'vitest';

const TRACKS = ['t0', 't1', 't2'];
const RUNS = 2_000;
const BUSY_MACHINE_MS = 120_000;
const LONGEST = 80;
const NOBODY: readonly string[] = [];
const NO_NAMES = { title: null, artist: null };

const ROW_EVENTS = {
  started: (trackId) => ({ type: 'started', trackId, names: NO_NAMES, attempt: null }),
  progressed: (trackId) => ({
    type: 'progressed',
    trackId,
    phase: 'downloading',
    names: NO_NAMES,
    attempt: null,
  }),
  completed: (trackId) => ({ type: 'completed', trackId, attempt: null }),
  failed: (trackId) => ({ type: 'failed', trackId, reason: 'unknown', attempt: null }),
  deleted: (trackId) => ({ type: 'deleted', trackId }),
  retrySent: (trackId) => ({ type: 'retrySent', trackId }),
  retried: (trackId) => ({ type: 'retried', trackId }),
  retryRefused: (trackId) => ({ type: 'retryRefused', trackId, refusal: 'unknown' }),
} satisfies Record<string, (trackId: string) => LifecycleEvent>;
const STREAM_EVENTS = ['eventsLost', 'streamDown', 'streamLive', 'roundDue'] as const;

interface Sent {
  readonly trackId: string;
  isFromBeforeGap: boolean;
  isFromBeforeRound: boolean;
}

function waitingFor({ owed, tracks }: World): readonly string[] {
  const waiting: string[] = [];
  let rest = owed;
  for (let next = nextQuestion(rest, tracks); next !== null; next = nextQuestion(rest, tracks)) {
    waiting.push(next.trackId);
    rest = nextOwed(rest, { type: 'asked', trackId: next.trackId }, tracks);
  }
  return waiting;
}

class World {
  owed: OwedAnswers = EMPTY_OWED;
  tracks: LifecycleState = EMPTY_LIFECYCLE;
  isDown = false;
  private hasGapSinceRound = false;
  private readonly askable = new Set<string>();
  readonly debts = new Set<string>();
  readonly sent: Sent[] = [];
  readonly unfair: string[] = [];
  private askedMeanwhile = new Map<string, readonly string[]>();

  private tell(event: OwedEvent): void {
    this.owed = nextOwed(this.owed, event, this.tracks);
    const before = this.askedMeanwhile;
    this.askedMeanwhile = new Map(
      waitingFor(this).map((trackId) => [trackId, before.get(trackId) ?? NOBODY]),
    );
  }

  private countForThoseThatWait(asked: string): void {
    this.askedMeanwhile.delete(asked);
    this.askedMeanwhile.forEach((others, trackId) => {
      if (others.includes(asked)) this.unfair.push(`${trackId} waits, ${asked} is asked again`);
      this.askedMeanwhile.set(trackId, [...others, asked]);
    });
  }

  row(event: LifecycleEvent): void {
    this.tracks = nextLifecycle(this.tracks, event)?.state ?? this.tracks;
    TRACKS.filter((trackId) => !this.isUnended(trackId)).forEach((trackId) => {
      this.debts.delete(trackId);
      this.askable.delete(trackId);
    });
    this.tell({ type: 'rowsChanged' });
  }

  stream(type: (typeof STREAM_EVENTS)[number]): void {
    if (type === 'eventsLost') {
      for (const trackId of this.unended()) {
        this.debts.add(trackId);
        this.askable.add(trackId);
      }
      this.sent.forEach((question) => {
        question.isFromBeforeGap = true;
      });
      this.hasGapSinceRound = true;
    }
    if (type === 'roundDue' && this.hasGapSinceRound) {
      for (const trackId of this.unended()) this.askable.add(trackId);
      this.sent.forEach((question) => {
        question.isFromBeforeRound = true;
      });
      this.hasGapSinceRound = false;
    }
    if (type === 'streamDown') this.isDown = true;
    if (type === 'streamLive') this.isDown = false;
    this.tell({ type });
  }

  ask(): string | null {
    const question = nextQuestion(this.owed, this.tracks);
    if (question === null) return null;
    const { trackId, row } = question;
    expect(isRunningRow(row)).toBe(true);
    expect(this.sent.map((sent) => sent.trackId)).not.toContain(trackId);
    expect(this.askable.has(trackId) || this.isDown).toBe(true);
    this.countForThoseThatWait(trackId);
    this.sent.push({ trackId, isFromBeforeGap: false, isFromBeforeRound: false });
    this.tell({ type: 'asked', trackId });
    return trackId;
  }

  settle(type: 'answered' | 'unsettled'): void {
    const question = this.sent.shift();
    if (question === undefined) return;
    if (type === 'answered' && !question.isFromBeforeGap) {
      this.debts.delete(question.trackId);
      if (!question.isFromBeforeRound) this.askable.delete(question.trackId);
    }
    this.tell({ type, trackId: question.trackId });
  }

  private unended(): readonly string[] {
    return TRACKS.filter((trackId) => this.isUnended(trackId));
  }

  private isUnended(trackId: string): boolean {
    const row = rowOf(this.tracks, trackId);
    return row !== undefined && isUnended(row);
  }
}

const anyStep = fc.oneof(
  fc
    .tuple(fc.constantFrom(...Object.values(ROW_EVENTS)), fc.constantFrom(...TRACKS))
    .map(([event, trackId]) => (world: World) => {
      world.row(event(trackId));
    }),
  fc.constantFrom(...STREAM_EVENTS).map((type) => (world: World) => {
    world.stream(type);
  }),
  fc.constant((world: World) => {
    world.ask();
  }),
  fc.constantFrom('answered', 'unsettled').map((type) => (world: World) => {
    world.settle(type);
  }),
);

function worldAfter(steps: readonly ((world: World) => void)[]): World {
  const world = new World();
  steps.forEach((step) => {
    step(world);
  });
  return world;
}

function askUntilQuiet(world: World): string[] {
  const asked: string[] = [];
  for (let next = world.ask(); next !== null; next = world.ask()) {
    asked.push(next);
    world.settle('answered');
  }
  return asked;
}

describe('a track whose events were lost, over any order of events', () => {
  it(
    'is asked about until one answer comes, and then never again',
    () => {
      fc.assert(
        fc.property(fc.array(anyStep, { maxLength: LONGEST, size: 'max' }), (steps) => {
          const world = worldAfter(steps);
          world.stream('streamLive');
          while (world.sent.length > 0) world.settle('unsettled');
          TRACKS.forEach((trackId) => {
            world.row({ type: 'retried', trackId });
          });
          const owing = [...world.debts];

          world.stream('roundDue');
          const asked = askUntilQuiet(world);
          world.stream('roundDue');

          expect(asked).toEqual(expect.arrayContaining(owing));
          expect(asked).toHaveLength(new Set(asked).size);
          expect(askUntilQuiet(world)).toEqual([]);
          expect(needsRound(world.owed)).toBe(false);
        }),
        { numRuns: RUNS },
      );
    },
    BUSY_MACHINE_MS,
  );

  it(
    'is asked about before any other track is asked about twice, once it waits for its turn',
    () => {
      fc.assert(
        fc.property(fc.array(anyStep, { maxLength: LONGEST, size: 'max' }), (steps) => {
          expect(worldAfter(steps).unfair).toEqual([]);
        }),
        { numRuns: RUNS },
      );
    },
    BUSY_MACHINE_MS,
  );

  it(
    'is owed nothing any more after sign-out',
    () => {
      fc.assert(
        fc.property(fc.array(anyStep, { maxLength: LONGEST, size: 'max' }), (steps) => {
          const { owed, tracks } = worldAfter(steps);

          const after = nextOwed(owed, { type: 'signedOut' }, tracks);

          expect(nextQuestion(after, tracks)).toBeNull();
          expect(needsRound(after)).toBe(false);
        }),
        { numRuns: RUNS },
      );
    },
    BUSY_MACHINE_MS,
  );
});

describe('a running track while the stream is down', () => {
  it('waits for the next round when it was deleted and started again before its turn came', () => {
    const start = ROW_EVENTS.started;
    const world = worldAfter([]);
    world.row(start('t0'));
    world.stream('streamDown');
    world.stream('roundDue');
    expect(nextQuestion(world.owed, world.tracks)?.trackId).toBe('t0');

    world.row(ROW_EVENTS.deleted('t0'));
    world.row(start('t0'));

    expect(world.ask()).toBeNull();
    world.stream('roundDue');
    expect(world.ask()).toBe('t0');
  });
});

describe('a running track whose question failed after the round', () => {
  it('is asked about at once when events are lost again', () => {
    const world = worldAfter([]);
    world.row(ROW_EVENTS.started('t0'));
    world.stream('eventsLost');
    expect(world.ask()).toBe('t0');
    world.stream('roundDue');
    world.settle('unsettled');
    expect(world.ask()).toBeNull();

    world.stream('eventsLost');

    expect(world.ask()).toBe('t0');
  });
});
