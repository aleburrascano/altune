import { testQueue } from '@testing/fakes/playback/testQueue';
import { waitFor } from '@testing-library/react-native';
import { asTrackId, isReady } from '@shared/catalog';
import { orderedQueueTracks, type QueueStoreAccess } from '@features/playback/core/queueTypes';
import type { LibraryTrack, SavedQueue } from '@features/playback/core/savedQueue';
import type { AcquisitionStatus } from '@shared/catalog';

import { signInTestUser } from '@testing/signInTestUser';
import { parseJson } from '@testing/typedDoubles';

import {
  resetPlaybackHealth,
  flushPlaybackHealth,
  testStores,
} from '@features/playback/__tests__/fakes';
import {
  currentOccurrence,
  currentTrackId,
  isSavedCurrentResumable,
  reconstructPlayOrder,
  resolveResumeStartIndex,
} from '@features/playback/core/savedQueueOrder';
import {
  planFirstWorkingRungReportingCurrent,
  planSavedTrackWhileRehydrating,
} from '@features/playback/core/queue/resume';
import { applyQueuePlan, queueGeneration } from '@features/playback/adapters/native/queue/plan';
import { EVENT_ROUTES } from '@testing/eventRoutes';

const THIRD_INDEX = 2;
const FOURTH_INDEX = 3;
const OUT_OF_RANGE_INDEX = 9;
const FAR_OUT_OF_RANGE_INDEX = 7;
const FAR_NEGATIVE_INDEX = -3;
const SAVED_RESUME_POSITION_MS = 4200;

function rebuildOnFirstWorkingRungReportingCurrent(
  queue: QueueStoreAccess,
  ...args: DropFirst<Parameters<typeof planFirstWorkingRungReportingCurrent>>
) {
  const { rung, currentFound, plan } = planFirstWorkingRungReportingCurrent(
    testStores().health,
    ...args,
  );
  applyQueuePlan(queue, plan);
  return { rung, currentFound };
}

function showSavedTrackWhileRehydrating(queue: QueueStoreAccess, saved: SavedQueue): number | null {
  const plan = planSavedTrackWhileRehydrating(saved);
  if (plan === null) return null;
  applyQueuePlan(queue, plan);
  return queueGeneration(queue);
}

type DropFirst<T extends unknown[]> = T extends [unknown, ...infer Rest] ? Rest : never;

describe('currentTrackId — resolving the saved cursor to an id', () => {
  it('returns the id at the saved index when it is in range', () => {
    expect(currentTrackId(['a', 'b', 'c'], 1)).toBe('b');
  });

  it('falls back to the first id when the saved index is out of range', () => {
    expect(currentTrackId(['a', 'b', 'c'], OUT_OF_RANGE_INDEX)).toBe('a');
  });

  it('falls back to the first id when the saved index is negative', () => {
    expect(currentTrackId(['a', 'b', 'c'], -1)).toBe('a');
  });

  it('returns the empty string when there are no saved ids', () => {
    expect(currentTrackId([], 0)).toBe('');
  });
});

describe('currentOccurrence — which copy of a duplicated id the saved cursor points at', () => {
  it('is 0 for the first copy', () => {
    expect(currentOccurrence(['a', 'b', 'a'], 0)).toBe(0);
  });

  it('counts the earlier copies of the same id', () => {
    expect(currentOccurrence(['a', 'b', 'a', 'a'], FOURTH_INDEX)).toBe(THIRD_INDEX);
  });

  it('is 0 when the saved index is out of range (the cursor falls back to the first id)', () => {
    expect(currentOccurrence(['a', 'b', 'a'], FAR_OUT_OF_RANGE_INDEX)).toBe(0);
    expect(currentOccurrence([], 0)).toBe(0);
  });
});

describe('resolveResumeStartIndex — where playback resumes against the currently valid ids', () => {
  it('is 0 when no valid ids remain', () => {
    expect(resolveResumeStartIndex(['a', 'b'], 1, [])).toBe(0);
  });

  it('follows the saved track by identity, not by its old position', () => {
    expect(resolveResumeStartIndex(['a', 'b', 'c'], THIRD_INDEX, ['x', 'c', 'y'])).toBe(1);
  });

  it('returns index 0 when the saved track is now the first valid id', () => {
    expect(resolveResumeStartIndex(['a', 'b', 'c'], THIRD_INDEX, ['c', 'x', 'y'])).toBe(0);
  });

  it('clamps to the saved index when no id was ever saved, not to the first valid track', () => {
    expect(resolveResumeStartIndex([], THIRD_INDEX, ['x', 'y', 'z', 'w'])).toBe(THIRD_INDEX);
  });

  it('clamps to the last valid index when the saved track is gone and the index overshoots', () => {
    expect(resolveResumeStartIndex(['a', 'b', 'c'], THIRD_INDEX, ['x', 'y'])).toBe(1);
  });

  it('clamps a negative saved index to 0 when the saved track is gone', () => {
    expect(resolveResumeStartIndex(['a'], FAR_NEGATIVE_INDEX, ['x', 'y'])).toBe(0);
  });

  it('lands on the second copy of a duplicated track when the second copy was playing', () => {
    expect(resolveResumeStartIndex(['a', 'b', 'a', 'c'], THIRD_INDEX, ['a', 'b', 'a', 'c'])).toBe(
      THIRD_INDEX,
    );
  });

  it('keeps the playing copy when an unavailable track before it was dropped', () => {
    expect(resolveResumeStartIndex(['a', 'b', 'a', 'c'], THIRD_INDEX, ['a', 'a', 'c'])).toBe(1);
  });

  it('falls back to the last copy when fewer copies remain than the saved occurrence', () => {
    expect(resolveResumeStartIndex(['a', 'a', 'a'], THIRD_INDEX, ['x', 'a', 'y', 'a'])).toBe(
      FOURTH_INDEX,
    );
  });
});

describe('reconstructPlayOrder — rebuilding the play order over the currently present tracks', () => {
  it('maps play ids to their positions in the natural order', () => {
    const { playOrder, currentIndex } = reconstructPlayOrder(
      ['a', 'b', 'c'],
      ['c', 'a', 'b'],
      'a',
      0,
    );

    expect(playOrder).toEqual([THIRD_INDEX, 0, 1]);
    expect(currentIndex).toBe(1);
  });

  it('drops play ids that are no longer present in the natural order', () => {
    const { playOrder, currentIndex } = reconstructPlayOrder(
      ['a', 'b'],
      ['a', 'ghost', 'b'],
      'b',
      0,
    );

    expect(playOrder).toEqual([0, 1]);
    expect(currentIndex).toBe(1);
  });

  it('keeps currentIndex at 0 when the current id is absent from the play ids', () => {
    const { playOrder, currentIndex } = reconstructPlayOrder(['a', 'b'], ['b', 'a'], 'missing', 0);

    expect(playOrder).toEqual([1, 0]);
    expect(currentIndex).toBe(0);
  });

  it('lands on the second copy of a duplicated track when the second copy was playing', () => {
    const { playOrder, currentIndex } = reconstructPlayOrder(
      ['a', 'b', 'a', 'c'],
      ['a', 'b', 'a', 'c'],
      'a',
      1,
    );

    expect(playOrder).toEqual([0, 1, THIRD_INDEX, FOURTH_INDEX]);
    expect(currentIndex).toBe(THIRD_INDEX);
  });

  it('stays on the first copy of a duplicated track when the first copy was playing', () => {
    const { currentIndex } = reconstructPlayOrder(['a', 'b', 'a'], ['a', 'b', 'a'], 'a', 0);

    expect(currentIndex).toBe(0);
  });

  it('maps each shuffled copy of a duplicated id to a distinct natural track', () => {
    const { playOrder, currentIndex } = reconstructPlayOrder(
      ['a', 'b', 'a'],
      ['a', 'a', 'b'],
      'a',
      1,
    );

    expect([...playOrder].sort()).toEqual([0, 1, THIRD_INDEX]);
    expect(playOrder).toEqual([0, THIRD_INDEX, 1]);
    expect(currentIndex).toBe(1);
  });

  it('falls back to the last copy when the play order holds fewer copies than the occurrence', () => {
    const { playOrder, currentIndex } = reconstructPlayOrder(
      ['a', 'b'],
      ['b', 'a'],
      'a',
      FOURTH_INDEX,
    );

    expect(playOrder).toEqual([1, 0]);
    expect(currentIndex).toBe(1);
  });

  it('reuses the last natural copy when the play order holds more copies than the natural order', () => {
    const { playOrder } = reconstructPlayOrder(['a', 'b'], ['a', 'b', 'a'], 'b', 0);

    expect(playOrder).toEqual([0, 1, 0]);
  });
});

describe('reconstructPlayOrder — reporting whether the saved current track was found', () => {
  it('reports found when the current id is among the play ids', () => {
    expect(reconstructPlayOrder(['a', 'b'], ['b', 'a'], 'a', 0).found).toBe(true);
  });

  it('reports found for the second copy of a duplicated track', () => {
    expect(reconstructPlayOrder(['a', 'a'], ['a', 'a'], 'a', 1).found).toBe(true);
  });

  it('reports not found when the current id is absent', () => {
    expect(reconstructPlayOrder(['a', 'b'], ['b', 'a'], 'missing', 0).found).toBe(false);
  });

  it('reports found for the first copy and not found when the id is gone', () => {
    expect(reconstructPlayOrder(['a', 'b'], ['a', 'b'], 'a', 1).found).toBe(true);
    expect(reconstructPlayOrder(['b'], ['b'], 'a', 0).found).toBe(false);
  });
});

describe('isSavedCurrentResumable — the resolveResumeStartIndex found flag', () => {
  it('is true when the saved current id is among the valid ids', () => {
    expect(isSavedCurrentResumable(['a', 'b', 'c'], 1, ['a', 'b'])).toBe(true);
  });

  it('is false when the saved current id was dropped, though an index is still clamped', () => {
    expect(isSavedCurrentResumable(['a', 'b', 'c'], 1, ['a', 'c'])).toBe(false);
    expect(resolveResumeStartIndex(['a', 'b', 'c'], 1, ['a', 'c'])).toBe(1);
  });

  it('is true for a kept duplicate occurrence', () => {
    expect(isSavedCurrentResumable(['a', 'b', 'a'], THIRD_INDEX, ['a', 'a'])).toBe(true);
  });
});

const { __http } = require('@testing/doubles/fetch.js');
const HEALTH_ROUTE = EVENT_ROUTES;
const HTTP_ACCEPTED = 202;

const INITIAL_STATE = testQueue.getState();

function track(id: string, status: AcquisitionStatus = 'ready'): LibraryTrack {
  return {
    id,
    acquisitionStatus: status,
    playback: {
      source: { kind: 'library', trackId: asTrackId(id) },
      title: `Track ${id}`,
      artist: 'Artist',
      artworkUrl: null,
      durationSeconds: 200,
    },
  };
}

type SavedOverrides = Omit<Partial<SavedQueue>, 'trackIds' | 'naturalOrder'> & {
  trackIds?: string[];
  naturalOrder?: string[];
};

function saved({
  trackIds = [],
  naturalOrder = [],
  ...overrides
}: SavedOverrides = {}): SavedQueue {
  return {
    currentIndex: 0,
    positionMs: 0,
    shuffled: false,
    repeatMode: 'off',
    source: null,
    ...overrides,
    trackIds: trackIds.map(asTrackId),
    naturalOrder: naturalOrder.map(asTrackId),
  };
}

function mapOf(...tracks: LibraryTrack[]): Map<string, LibraryTrack> {
  return new Map(tracks.map((t) => [t.id, t]));
}

function orderedIds(): string[] {
  return orderedQueueTracks(testQueue.getState()).map((t) =>
    t.source.kind === 'library' ? t.source.trackId : '',
  );
}

beforeEach(async () => {
  await signInTestUser();
  testQueue.setState(INITIAL_STATE, true);
  resetPlaybackHealth();
  __http.reply(HEALTH_ROUTE, { status: HTTP_ACCEPTED });
});

describe('planSavedTrackWhileRehydrating', () => {
  it('returns the steps as data and leaves the queue untouched', () => {
    const plan = planSavedTrackWhileRehydrating(
      saved({
        positionMs: 900,
        currentTrack: {
          id: asTrackId('a'),
          title: 'A',
          artist: 'X',
          artworkUrl: null,
          durationSeconds: 10,
          acquisitionStatus: 'ready',
        },
      }),
    );

    expect(plan?.map((step) => step.kind)).toEqual(['load', 'resumePosition']);
    expect(testQueue.getState().tracks).toHaveLength(0);
  });
});

describe('showSavedTrackWhileRehydrating', () => {
  it('does nothing and returns null when there is no ready current track', () => {
    expect(showSavedTrackWhileRehydrating(testQueue, saved())).toBeNull();
    const pending = saved({
      currentTrack: {
        id: asTrackId('a'),
        title: 'A',
        artist: 'X',
        artworkUrl: null,
        durationSeconds: null,
        acquisitionStatus: 'pending',
      },
    });
    expect(showSavedTrackWhileRehydrating(testQueue, pending)).toBeNull();
    expect(testQueue.getState().tracks).toHaveLength(0);
  });

  it('loads the saved track alone with its position and returns the new generation', () => {
    const generation = showSavedTrackWhileRehydrating(
      testQueue,
      saved({
        positionMs: 4200,
        source: { kind: 'search', query: 'q' },
        currentTrack: {
          id: asTrackId('a'),
          title: 'A',
          artist: 'X',
          artworkUrl: null,
          durationSeconds: 10,
          acquisitionStatus: 'ready',
        },
      }),
    );
    const s = testQueue.getState();
    expect(generation).toBe(s.generation);
    expect(orderedIds()).toEqual(['a']);
    expect(s.resumePositionMs).toBe(SAVED_RESUME_POSITION_MS);
    expect(s.source).toEqual({ kind: 'search', query: 'q' });
  });
});

describe('natural-order rung', () => {
  function isReadyIn(m: Map<string, LibraryTrack>): (id: string) => boolean {
    return (id) => isReady(m.get(id)?.acquisitionStatus);
  }

  it('skips the natural rung without a saved natural order', () => {
    const m = mapOf(track('a'));
    const s = saved({ trackIds: ['a'] });
    expect(
      rebuildOnFirstWorkingRungReportingCurrent(testQueue, s, m, isReadyIn(m), null).rung,
    ).toBe('play_order');
  });

  it('exhausts when no natural-order track is still ready', () => {
    const m = mapOf(track('a', 'failed'));
    const s = saved({ trackIds: ['a'], naturalOrder: ['a'] });
    expect(
      rebuildOnFirstWorkingRungReportingCurrent(testQueue, s, m, isReadyIn(m), null).rung,
    ).toBe('exhausted');
  });

  it('restores the shuffled play order over the natural order, skipping unready tracks', () => {
    const m = mapOf(track('a'), track('b', 'pending'), track('c'), track('d'));
    const s = saved({
      naturalOrder: ['a', 'b', 'c', 'd'],
      trackIds: ['d', 'b', 'a', 'c'],
      currentIndex: 2,
      shuffled: true,
    });
    const outcome = rebuildOnFirstWorkingRungReportingCurrent(testQueue, s, m, isReadyIn(m), {
      kind: 'library',
    });
    expect(outcome.rung).toBe('natural');
    const state = testQueue.getState();
    expect(state.tracks.map((t) => (t.source.kind === 'library' ? t.source.trackId : ''))).toEqual([
      'a',
      'c',
      'd',
    ]);
    expect(orderedIds()).toEqual(['d', 'a', 'c']);
    expect(state.currentTrack()?.title).toBe('Track a');
    expect(state.shuffled).toBe(true);
    expect(state.source).toEqual({ kind: 'library' });
  });
});

describe('play-order rung', () => {
  function neverReady() {
    return false;
  }

  it('exhausts when no saved track is ready', () => {
    const m = mapOf(track('a', 'pending'));
    const s = saved({ trackIds: ['a', 'zz'] });
    expect(rebuildOnFirstWorkingRungReportingCurrent(testQueue, s, m, neverReady, null).rung).toBe(
      'exhausted',
    );
  });

  it('loads the ready tracks in saved order and follows the current track by identity', () => {
    const m = mapOf(track('a'), track('b', 'failed'), track('c'));
    const s = saved({ trackIds: ['a', 'b', 'c'], currentIndex: 2 });
    expect(rebuildOnFirstWorkingRungReportingCurrent(testQueue, s, m, neverReady, null).rung).toBe(
      'play_order',
    );
    const state = testQueue.getState();
    expect(orderedIds()).toEqual(['a', 'c']);
    expect(state.currentTrack()?.title).toBe('Track c');
    expect(state.shuffled).toBe(false);
  });

  it('marks the queue shuffled when the saved state was shuffled', () => {
    const m = mapOf(track('a'), track('b'));
    const s = saved({ trackIds: ['b', 'a'], shuffled: true });
    expect(rebuildOnFirstWorkingRungReportingCurrent(testQueue, s, m, neverReady, null).rung).toBe(
      'play_order',
    );
    expect(testQueue.getState().shuffled).toBe(true);
  });
});

describe('rebuildOnFirstWorkingRungReportingCurrent', () => {
  function isReadyIn(m: Map<string, LibraryTrack>): (id: string) => boolean {
    return (id) => isReady(m.get(id)?.acquisitionStatus);
  }

  async function reportedTally(): Promise<Record<string, unknown>> {
    flushPlaybackHealth();
    await waitFor(() => expect(__http.countFor(HEALTH_ROUTE)).toBe(1));
    const event = parseJson<{ type: string; payload: Record<string, unknown> }>(__http.last().body);
    expect(event.type).toBe('playback_health');
    return event.payload;
  }

  it('records the natural-order rung when the saved natural order rebuilds', async () => {
    const m = mapOf(track('a'), track('b'));
    const s = saved({ naturalOrder: ['a', 'b'], trackIds: ['b', 'a'], shuffled: true });

    expect(
      rebuildOnFirstWorkingRungReportingCurrent(testQueue, s, m, isReadyIn(m), null).rung,
    ).toBe('natural');

    expect(orderedIds()).toEqual(['b', 'a']);
    expect(await reportedTally()).toMatchObject({
      queue_rebuild_natural: 1,
      queue_rebuild_play_order: 0,
      queue_rebuild_exhausted: 0,
    });
  });

  it('records the degraded rung when only the play order is left to rebuild from', async () => {
    const m = mapOf(track('a'), track('b'));
    const s = saved({ naturalOrder: [], trackIds: ['b', 'a'] });

    expect(
      rebuildOnFirstWorkingRungReportingCurrent(testQueue, s, m, isReadyIn(m), null).rung,
    ).toBe('play_order');

    expect(orderedIds()).toEqual(['b', 'a']);
    expect(await reportedTally()).toMatchObject({
      queue_rebuild_natural: 0,
      queue_rebuild_play_order: 1,
      queue_rebuild_exhausted: 0,
    });
  });

  it('records an exhausted ladder when no rung can rebuild anything', async () => {
    const m = mapOf(track('a', 'pending'));
    const s = saved({ naturalOrder: ['a'], trackIds: ['a'] });

    expect(
      rebuildOnFirstWorkingRungReportingCurrent(testQueue, s, m, isReadyIn(m), null).rung,
    ).toBe('exhausted');

    expect(testQueue.getState().tracks).toHaveLength(0);
    expect(await reportedTally()).toMatchObject({
      queue_rebuild_natural: 0,
      queue_rebuild_play_order: 0,
      queue_rebuild_exhausted: 1,
    });
  });
});
