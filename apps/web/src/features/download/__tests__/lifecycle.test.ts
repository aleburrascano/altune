import type { Fields } from '@features/download/__tests__/sharedCases';
import {
  eventOf,
  generatedEvents,
  namedCases,
  stateOf,
} from '@features/download/__tests__/sharedCases';
import type { LifecycleEvent, LifecycleState } from '@features/download/core/lifecycle';
import { EMPTY_LIFECYCLE, nextLifecycle } from '@features/download/core/lifecycle';
import { IN_FLIGHT_PHASES, phaseRank } from '@features/download/core/phase';
import { fieldsOf, listOf, numberOf, textOf } from '@shared/apiClient';
import fc from 'fast-check';
import { describe, expect, it } from 'vitest';

const STATUS_LIMIT = 256;
const NO_META = { title: null, artist: null };
const META = { title: 'First Light', artist: 'Ada Artist' };

function stateWith(
  phase: 'finding' | 'downloading' | 'finishing' | 'done' | 'failed' | 'retrying',
  status: 'pending' | 'ready' | 'failed',
): LifecycleState {
  return {
    entries: { t1: { trackId: 't1', phase, ...META } },
    statuses: { t1: status },
  };
}

function apply(state: LifecycleState, event: LifecycleEvent): LifecycleState {
  return nextLifecycle(state, event)?.state ?? state;
}

interface Run {
  readonly state: LifecycleState;
  readonly commands: readonly unknown[] | null;
}

function runAll(state: LifecycleState, events: readonly LifecycleEvent[]): Run {
  return events.reduce<Run>(
    (run, event) => {
      const step = nextLifecycle(run.state, event);
      return step === null
        ? { state: run.state, commands: null }
        : { state: step.state, commands: step.commands };
    },
    { state, commands: [] },
  );
}

function eventsOf(test: Fields): LifecycleEvent[] {
  if (test.generate !== undefined) return generatedEvents(test.generate, 'generate');
  return listOf(test.events, 'events', eventOf);
}

describe('nextLifecycle: the cases shared with the Swift app', () => {
  it.each(namedCases('lifecycle.json'))('%s', (_name, test) => {
    const initial = test.state === undefined ? EMPTY_LIFECYCLE : stateOf(test.state, 'state');
    const run = runAll(initial, eventsOf(test));
    const expected = fieldsOf(test.expect, 'expect');

    if (expected.dropped === true) {
      expect(run.commands).toBeNull();
      return;
    }
    if (expected.state !== undefined) {
      expect(run.state).toEqual(expected.state);
      expect(run.commands).toEqual(expected.commands);
    }
    if (expected.statusCount !== undefined) {
      expect(Object.keys(run.state.statuses)).toHaveLength(
        numberOf(expected.statusCount, 'statusCount'),
      );
      expect(run.state.statuses).toMatchObject(fieldsOf(expected.statusesInclude, 'include'));
      listOf(expected.statusesAbsent, 'absent', textOf).forEach((id) => {
        expect(run.state.statuses[id]).toBeUndefined();
      });
    }
  });
});

describe('nextLifecycle: stale events are dropped', () => {
  it.each<[string, LifecycleState, LifecycleEvent]>([
    [
      'a start for a track already ready',
      { entries: {}, statuses: { t1: 'ready' } },
      { type: 'started', trackId: 't1', meta: META },
    ],
    [
      'a start once downloading',
      stateWith('downloading', 'pending'),
      { type: 'started', trackId: 't1', meta: META },
    ],
    [
      'a start after failed',
      stateWith('failed', 'failed'),
      { type: 'started', trackId: 't1', meta: META },
    ],
    [
      'progress backwards',
      stateWith('finishing', 'pending'),
      { type: 'progressed', trackId: 't1', phase: 'finding', meta: NO_META },
    ],
    [
      'progress after done',
      stateWith('done', 'ready'),
      { type: 'progressed', trackId: 't1', phase: 'downloading', meta: NO_META },
    ],
    [
      'a dwell timer for a track that moved on',
      stateWith('downloading', 'pending'),
      { type: 'timer', trackId: 't1', timer: 'dwell' },
    ],
    [
      'a timer for a track no longer listed',
      EMPTY_LIFECYCLE,
      { type: 'timer', trackId: 't1', timer: 'hold' },
    ],
    [
      'a refused retry on a track that is not failed',
      stateWith('downloading', 'pending'),
      { type: 'retryRefused', trackId: 't1' },
    ],
  ])('drops %s', (_name, state, event) => {
    expect(nextLifecycle(state, event)).toBeNull();
  });
});

describe('nextLifecycle: events that move a track', () => {
  it('starts from nothing at finding with the title and artist', () => {
    const step = nextLifecycle(EMPTY_LIFECYCLE, { type: 'started', trackId: 't1', meta: META });

    expect(step?.state.entries.t1).toEqual({ trackId: 't1', phase: 'finding', ...META });
    expect(step?.state.statuses.t1).toBe('pending');
  });

  it('accepts a repeated start while still finding', () => {
    const step = nextLifecycle(stateWith('finding', 'pending'), {
      type: 'started',
      trackId: 't1',
      meta: NO_META,
    });

    expect(step?.state.entries.t1?.title).toBe('First Light');
  });

  it('starts again after a failure whose entry is gone, so a retry shows', () => {
    const step = nextLifecycle(
      { entries: {}, statuses: { t1: 'failed' } },
      { type: 'started', trackId: 't1', meta: META },
    );

    expect(step?.state.entries.t1?.phase).toBe('finding');
  });

  it('moves forward and keeps the known title when progress carries none', () => {
    const state = apply(stateWith('finding', 'pending'), {
      type: 'progressed',
      trackId: 't1',
      phase: 'downloading',
      meta: NO_META,
    });

    expect(state.entries.t1).toEqual({ trackId: 't1', phase: 'downloading', ...META });
  });

  it('lists a track first seen in progress', () => {
    const state = apply(EMPTY_LIFECYCLE, {
      type: 'progressed',
      trackId: 't9',
      phase: 'finishing',
      meta: NO_META,
    });

    expect(state.entries.t9?.phase).toBe('finishing');
  });

  it('completes into finishing, then done after the dwell, then leaves after the hold', () => {
    const completed = nextLifecycle(stateWith('downloading', 'pending'), {
      type: 'completed',
      trackId: 't1',
    });
    const done = nextLifecycle(completed?.state ?? EMPTY_LIFECYCLE, {
      type: 'timer',
      trackId: 't1',
      timer: 'dwell',
    });
    const gone = nextLifecycle(done?.state ?? EMPTY_LIFECYCLE, {
      type: 'timer',
      trackId: 't1',
      timer: 'hold',
    });

    expect(completed?.state.entries.t1?.phase).toBe('finishing');
    expect(completed?.state.statuses.t1).toBe('ready');
    expect(completed?.commands).toContainEqual({
      kind: 'start',
      trackId: 't1',
      timer: 'dwell',
      ms: 500,
    });
    expect(done?.state.entries.t1?.phase).toBe('done');
    expect(done?.commands).toContainEqual({
      kind: 'start',
      trackId: 't1',
      timer: 'hold',
      ms: 1_200,
    });
    expect(gone?.state.entries.t1).toBeUndefined();
  });

  it('shows a replace failure as failed while the track stays ready', () => {
    const step = nextLifecycle(stateWith('downloading', 'ready'), {
      type: 'replaceFailed',
      trackId: 't1',
    });

    expect(step?.state.entries.t1?.phase).toBe('failed');
    expect(step?.state.statuses.t1).toBe('ready');
  });

  it('forgets a deleted track entirely', () => {
    const state = apply(stateWith('downloading', 'pending'), { type: 'deleted', trackId: 't1' });

    expect(state).toEqual(EMPTY_LIFECYCLE);
  });

  it('restarts a retrying entry at finding when its retry is accepted', () => {
    const step = nextLifecycle(stateWith('retrying', 'failed'), { type: 'retried', trackId: 't1' });

    expect(step?.state.entries.t1?.phase).toBe('finding');
    expect(step?.state.statuses.t1).toBe('pending');
    expect(step?.commands).toEqual([{ kind: 'clear', trackId: 't1' }]);
  });

  it('holds a retrying entry again when its retry is refused', () => {
    const step = nextLifecycle(stateWith('retrying', 'failed'), {
      type: 'retryRefused',
      trackId: 't1',
    });

    expect(step?.commands).toContainEqual({
      kind: 'start',
      trackId: 't1',
      timer: 'hold',
      ms: 4_000,
    });
  });
});

describe('nextLifecycle: a failed entry lingers', () => {
  const twoTracks: LifecycleState = {
    entries: {
      t1: { trackId: 't1', phase: 'failed', ...META },
      t2: { trackId: 't2', phase: 'downloading', title: 'Other', artist: null },
    },
    statuses: { t1: 'failed', t2: 'pending' },
  };

  it('holds it for four seconds when it fails', () => {
    const step = nextLifecycle(stateWith('downloading', 'pending'), {
      type: 'failed',
      trackId: 't1',
    });

    expect(step?.state.entries.t1?.phase).toBe('failed');
    expect(step?.commands).toContainEqual({
      kind: 'start',
      trackId: 't1',
      timer: 'hold',
      ms: 4_000,
    });
  });

  it('keeps it, and holds again, while another download is running', () => {
    const step = nextLifecycle(twoTracks, { type: 'timer', trackId: 't1', timer: 'hold' });

    expect(step?.state.entries.t1?.phase).toBe('failed');
    expect(step?.commands).toContainEqual({
      kind: 'start',
      trackId: 't1',
      timer: 'hold',
      ms: 4_000,
    });
  });

  it('removes it once nothing else is running', () => {
    const alone = {
      ...twoTracks,
      entries: {
        t1: twoTracks.entries.t1 ?? { trackId: 't1', phase: 'failed' as const, ...META },
      },
    };

    const step = nextLifecycle(alone, { type: 'timer', trackId: 't1', timer: 'hold' });

    expect(step?.state.entries).toEqual({});
  });
});

describe('nextLifecycle: sign-out and bounds', () => {
  it('clears every entry and every timer', () => {
    const step = nextLifecycle(stateWith('downloading', 'pending'), { type: 'signedOut' });

    expect(step?.state).toEqual(EMPTY_LIFECYCLE);
    expect(step?.commands).toEqual([{ kind: 'clearAll' }]);
  });

  it('remembers at most 256 statuses, dropping the oldest', () => {
    const state = Array.from({ length: 300 }, (_unused, index) => `t${String(index)}`).reduce(
      (current, trackId) => apply(current, { type: 'completed', trackId }),
      EMPTY_LIFECYCLE,
    );

    expect(Object.keys(state.statuses)).toHaveLength(STATUS_LIMIT);
    expect(state.statuses.t0).toBeUndefined();
    expect(state.statuses.t299).toBe('ready');
  });
});

describe('nextLifecycle: any order of events', () => {
  const MORE_TRACKS = 600;

  function eventsAbout(trackId: fc.Arbitrary<string>): fc.Arbitrary<LifecycleEvent> {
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

  it('moves a row to an earlier step only while its retry waits, or when its result comes in', () => {
    const oneTrack = eventsAbout(fc.constant('t1'));

    fc.assert(
      fc.property(fc.array(oneTrack), (events) => {
        events.reduce<LifecycleState>((state, event) => {
          const next = apply(state, event);
          const before = state.entries.t1?.phase;
          const after = next.entries.t1?.phase;
          const mayGoBack = before === 'retrying' || event.type === 'completed';
          if (before !== undefined && after !== undefined && !mayGoBack) {
            expect(phaseRank(after)).toBeGreaterThanOrEqual(phaseRank(before));
          }
          return next;
        }, EMPTY_LIFECYCLE);
      }),
    );
  });

  it('never remembers more than 256 statuses', () => {
    const manyTracks = eventsAbout(fc.nat({ max: MORE_TRACKS }).map(String));
    const full: LifecycleState = {
      entries: {},
      statuses: Object.fromEntries(
        Array.from({ length: STATUS_LIMIT }, (_unused, index) => [String(index), 'ready']),
      ),
    };

    fc.assert(
      fc.property(fc.array(manyTracks), (events) => {
        const { statuses } = events.reduce(apply, full);

        expect(Object.keys(statuses).length).toBeLessThanOrEqual(STATUS_LIMIT);
      }),
    );
  });
});
