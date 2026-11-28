import { asTrackId } from '@shared/catalog';
import type { PlaybackTrack } from '@shared/playback';
import { useQueueStore } from '@shared/playback';

import { savedQueueLists } from '@features/player/core/queueSaveWindow';
import { libraryTrack, previewTrack } from '@features/player/__tests__/fixtures';
const MAX_SAVED_QUEUE_IDS = 10_000;

const OVERFLOW = 2_000;
const BIG_QUEUE_SIZE = MAX_SAVED_QUEUE_IDS + OVERFLOW;
const LAST_INDEX = BIG_QUEUE_SIZE - 1;
const HALF = 2;
const MIDDLE_INDEX = BIG_QUEUE_SIZE / HALF;
const SHIFTED_START = BIG_QUEUE_SIZE - MAX_SAVED_QUEUE_IDS;
const DUPLICATE_COUNT = 3;
const AFTER_PREVIEW = HALF;

function queueOf(...ids: string[]): PlaybackTrack[] {
  return ids.map((id) => libraryTrack({ source: { kind: 'library', trackId: asTrackId(id) } }));
}

function load(queue: PlaybackTrack[], index: number): void {
  useQueueStore.getState().clearQueue();
  useQueueStore.getState().loadQueue(queue, index, null);
}

function sorted(ids: string[]): string[] {
  return [...ids].sort();
}

describe('savedQueueLists', () => {
  beforeEach(() => {
    useQueueStore.getState().clearQueue();
  });

  it('returns empty lists for an empty queue', () => {
    expect(savedQueueLists(useQueueStore.getState())).toEqual({
      trackIds: [],
      naturalOrder: [],
      currentIndex: 0,
    });
  });

  it('returns the one id of a one-track library queue', () => {
    load(queueOf('a'), 0);

    expect(savedQueueLists(useQueueStore.getState())).toEqual({
      trackIds: ['a'],
      naturalOrder: ['a'],
      currentIndex: 0,
    });
  });

  it('leaves out a preview track between library tracks and counts library tracks only', () => {
    const [a, c] = queueOf('a', 'c');
    load([a!, previewTrack(), c!], AFTER_PREVIEW);

    expect(savedQueueLists(useQueueStore.getState())).toEqual({
      trackIds: ['a', 'c'],
      naturalOrder: ['a', 'c'],
      currentIndex: 1,
    });
  });

  it.each([0, MIDDLE_INDEX, LAST_INDEX])(
    'caps a 12000-track queue at 10000 ids per list with the current track at %i',
    (index) => {
      const ids = Array.from({ length: BIG_QUEUE_SIZE }, (_, i) => `t${i}`);
      load(queueOf(...ids), index);

      const lists = savedQueueLists(useQueueStore.getState());

      expect(lists.trackIds.length).toBeLessThanOrEqual(MAX_SAVED_QUEUE_IDS);
      expect(lists.naturalOrder.length).toBeLessThanOrEqual(MAX_SAVED_QUEUE_IDS);
      expect(lists.trackIds[lists.currentIndex]).toBe(`t${index}`);
      expect(sorted(lists.naturalOrder)).toEqual(sorted(lists.trackIds));
    },
  );

  it('shifts the window when the same store is read again after the index moves', () => {
    const ids = Array.from({ length: BIG_QUEUE_SIZE }, (_, i) => `t${i}`);
    load(queueOf(...ids), 0);

    const first = savedQueueLists(useQueueStore.getState());
    useQueueStore.setState({ currentIndex: LAST_INDEX });
    const second = savedQueueLists(useQueueStore.getState());

    expect(first.trackIds[0]).toBe('t0');
    expect(second.trackIds[0]).toBe(`t${SHIFTED_START}`);
    expect(second.trackIds[second.currentIndex]).toBe(`t${LAST_INDEX}`);
  });

  it('keeps a duplicated id in naturalOrder as many times as it appears in the window', () => {
    const ids = ['d', 'x', 'd', 'y', 'd'];
    load(queueOf(...ids), 0);

    const lists = savedQueueLists(useQueueStore.getState());

    expect(lists.naturalOrder.filter((id) => id === 'd')).toHaveLength(DUPLICATE_COUNT);
    expect(lists.naturalOrder).toEqual(ids);
  });
});
