import type { CaseEvent, CaseState, Fields } from '@features/download/__tests__/sharedCases';
import {
  commandsWhereAStartStops,
  EMPTY_CASE,
  eventOf,
  exactly,
  generatedEvents,
  namedCases,
  sameMeaning,
  stateOf,
  stepCase,
} from '@features/download/__tests__/sharedCases';
import { IN_FLIGHT_PHASES, phaseRank } from '@features/download/core/phase';
import { fieldsOf, listOf, numberOf, textOf } from '@shared/apiClient';
import fc from 'fast-check';
import { describe, expect, it } from 'vitest';

const STATUS_LIMIT = 256;
const NO_META = { title: null, artist: null };
const META = { title: 'First Light', artist: 'Ada Artist' };

function apply(state: CaseState, event: CaseEvent): CaseState {
  return stepCase(state, event)?.state ?? state;
}

interface Run {
  readonly state: CaseState;
  readonly commands: readonly unknown[] | null;
}

function runAll(state: CaseState, events: readonly CaseEvent[]): Run {
  return events.reduce<Run>(
    (run, event) => {
      const step = stepCase(run.state, event);
      return step === null
        ? { state: run.state, commands: null }
        : { state: step.state, commands: step.commands };
    },
    { state, commands: [] },
  );
}

function eventsOf(test: Fields): CaseEvent[] {
  if (test.generate !== undefined) return generatedEvents(test.generate, 'generate');
  return listOf(test.events, 'events', eventOf);
}

describe('where each song stands: the cases shared with the Swift app', () => {
  const shapes = ['events', 'generate'].flatMap((given) => [
    ['name', given, 'expect'],
    ['name', 'state', given, 'expect'],
  ]);
  const answers = [
    ['dropped'],
    ['state', 'commands'],
    ['statusCount', 'statusesInclude', 'statusesAbsent'],
    ['entryCount', 'entriesInclude', 'entriesAbsent'],
  ];

  it.each(namedCases('lifecycle.json', { shapes }))('%s', (_name, test) => {
    const initial = test.state === undefined ? EMPTY_CASE : stateOf(test.state, 'state');
    const run = runAll(initial, eventsOf(test));
    const expected = exactly(test.expect, 'expect', ...answers);

    if ('dropped' in expected) {
      expect(run.commands === null).toBe(expected.dropped);
      return;
    }
    if ('state' in expected) {
      expect(run.state).toEqual(sameMeaning(stateOf(expected.state, 'expect.state')));
      expect(run.commands).toEqual(commandsWhereAStartStops(expected.commands, 'expect.commands'));
      return;
    }
    if ('entryCount' in expected) {
      const listed = Object.entries(run.state.entries).map(
        ([id, { phase }]) => [id, phase] as const,
      );
      const phases: Fields = Object.fromEntries(listed);
      expect(listed).toHaveLength(numberOf(expected.entryCount, 'entryCount'));
      expect(phases).toMatchObject(fieldsOf(expected.entriesInclude, 'include'));
      listOf(expected.entriesAbsent, 'absent', textOf).forEach((id) => {
        expect(phases).not.toHaveProperty(id);
      });
      return;
    }
    expect(Object.keys(run.state.statuses)).toHaveLength(
      numberOf(expected.statusCount, 'statusCount'),
    );
    expect(run.state.statuses).toMatchObject(fieldsOf(expected.statusesInclude, 'include'));
    listOf(expected.statusesAbsent, 'absent', textOf).forEach((id) => {
      expect(run.state.statuses).not.toHaveProperty(id);
    });
  });
});

describe('how many songs are remembered', () => {
  const COMPLETIONS = Array.from(
    { length: 300 },
    (_unused, index) => ({ type: 'completed', trackId: `t${String(index)}` }) as const,
  );

  it('lists at most 256 finished songs, and the oldest leaves with its timer', () => {
    const full = COMPLETIONS.slice(0, STATUS_LIMIT).reduce<CaseState>(apply, EMPTY_CASE);

    const oneMore: CaseEvent = { type: 'completed', trackId: 'one-more' };

    const { entries } = apply(full, oneMore);

    expect(Object.keys(entries)).toHaveLength(STATUS_LIMIT);
    expect(entries).not.toHaveProperty('t0');
    expect(entries).toHaveProperty('one-more');
    expect(stepCase(full, oneMore)?.commands).toContainEqual({ kind: 'clear', trackId: 't0' });
  });

  it('keeps every running and failed song listed, however many finish after it', () => {
    const waiting: readonly CaseEvent[] = [
      { type: 'started', trackId: 'running', meta: META },
      { type: 'failed', trackId: 'failed' },
    ];

    const { entries } = [...waiting, ...COMPLETIONS].reduce<CaseState>(apply, EMPTY_CASE);

    expect(entries.running?.phase).toBe('finding');
    expect(entries.failed?.phase).toBe('failed');
  });

  it('counts a song whose retry was refused as failed again, and keeps that one', () => {
    const failures = COMPLETIONS.slice(0, STATUS_LIMIT).map(
      ({ trackId }): CaseEvent => ({ type: 'failed', trackId }),
    );
    const refusedOnceFull: readonly CaseEvent[] = [
      { type: 'retrySent', trackId: 't0' },
      { type: 'failed', trackId: 'one-more' },
      { type: 'retryRefused', trackId: 't0' },
    ];

    const { entries } = [...failures, ...refusedOnceFull].reduce(apply, EMPTY_CASE);

    expect(Object.keys(entries)).toHaveLength(STATUS_LIMIT);
    expect(entries.t0?.phase).toBe('failed');
    expect(entries).not.toHaveProperty('t1');
  });
});

describe('where each song stands, in any order of events', () => {
  const MORE_TRACKS = 600;

  function eventsAbout(trackId: fc.Arbitrary<string>): fc.Arbitrary<CaseEvent> {
    const meta = fc.constant(NO_META);
    return fc.oneof(
      fc.record({ type: fc.constant('started' as const), trackId, meta }),
      fc.record({
        type: fc.constant('progressed' as const),
        trackId,
        phase: fc.constantFrom(...IN_FLIGHT_PHASES),
        meta,
      }),
      fc.record({
        type: fc.constantFrom(
          'completed' as const,
          'failed' as const,
          'replaceFailed' as const,
          'deleted' as const,
          'dismissed' as const,
          'retrySent' as const,
          'retried' as const,
          'retryRefused' as const,
        ),
        trackId,
      }),
      fc.record({
        type: fc.constant('timer' as const),
        trackId,
        timer: fc.constantFrom('dwell' as const, 'hold' as const),
      }),
    );
  }

  it('moves a row to an earlier step only while its retry waits, when a failed song starts, or when a completion comes in', () => {
    const oneTrack = eventsAbout(fc.constant('t1'));

    fc.assert(
      fc.property(fc.array(oneTrack), (events) => {
        events.reduce<CaseState>((state, event) => {
          const next = apply(state, event);
          const before = state.entries.t1?.phase;
          const after = next.entries.t1?.phase;
          const isStartedAgain = before === 'failed' && event.type === 'started';
          const mayGoBack = before === 'retrying' || isStartedAgain || event.type === 'completed';
          if (before !== undefined && after !== undefined && !mayGoBack) {
            expect(phaseRank(after)).toBeGreaterThanOrEqual(phaseRank(before));
          }
          return next;
        }, EMPTY_CASE);
      }),
    );
  });

  it('takes a failed song off the list only when it is dismissed, cleared or deleted', () => {
    const ends = ['dismissed', 'failedCleared', 'deleted'];
    const cleared = fc.constant<CaseEvent>({ type: 'failedCleared' });
    const oneTrack = fc.oneof(
      { weight: 8, arbitrary: eventsAbout(fc.constant('t1')) },
      { weight: 1, arbitrary: cleared },
    );

    fc.assert(
      fc.property(fc.array(oneTrack), (events) => {
        events.reduce<CaseState>((state, event) => {
          const next = apply(state, event);
          const isGone = state.entries.t1?.phase === 'failed' && next.entries.t1 === undefined;
          if (isGone) expect(ends).toContain(event.type);
          return next;
        }, EMPTY_CASE);
      }),
    );
  });

  it('never remembers more than 256 songs that left the list', () => {
    const manyTracks = eventsAbout(fc.nat({ max: MORE_TRACKS }).map(String));
    const full: CaseState = {
      entries: {},
      statuses: Object.fromEntries(
        Array.from({ length: STATUS_LIMIT }, (_unused, index) => [String(index), 'ready']),
      ),
    };

    fc.assert(
      fc.property(fc.array(manyTracks), (events) => {
        const { entries, statuses } = events.reduce(apply, full);
        const past = Object.keys(statuses).filter((trackId) => entries[trackId] === undefined);

        expect(past.length).toBeLessThanOrEqual(STATUS_LIMIT);
      }),
    );
  });
});
