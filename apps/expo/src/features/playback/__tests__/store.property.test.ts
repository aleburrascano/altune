import { testQueue } from '@testing/fakes/playback/testQueue';
import fc from 'fast-check';
import { asTrackId, type PlaybackTrack } from '@shared/catalog';
import { orderedQueueTracks } from '@features/playback/core/queue/state';

const INITIAL_STATE = testQueue.getState();
const TWO_TRACKS = 2;
const THREE_TRACKS = 3;
const FOUR_TRACKS = 4;

function track(id: string): PlaybackTrack {
  return {
    source: { kind: 'library', trackId: asTrackId(id) },
    title: `Track ${id}`,
    artist: 'Test Artist',
    artworkUrl: null,
  };
}

function identity(length: number): number[] {
  return Array.from({ length }, (_, i) => i);
}

type Action =
  | { type: 'enqueue' }
  | { type: 'playNext' }
  | { type: 'reorder'; from: number; to: number }
  | { type: 'remove'; index: number }
  | { type: 'clearUpcoming' }
  | { type: 'toggleShuffle' }
  | { type: 'cycleRepeat' }
  | { type: 'skipNext' }
  | { type: 'skipToIndex'; index: number };

const indexArb = fc.integer({ min: -2, max: 12 });

const actionArb: fc.Arbitrary<Action> = fc.oneof(
  fc.constant<Action>({ type: 'enqueue' }),
  fc.constant<Action>({ type: 'playNext' }),
  fc.record({ type: fc.constant('reorder' as const), from: indexArb, to: indexArb }),
  fc.record({ type: fc.constant('remove' as const), index: indexArb }),
  fc.constant<Action>({ type: 'clearUpcoming' }),
  fc.constant<Action>({ type: 'toggleShuffle' }),
  fc.constant<Action>({ type: 'cycleRepeat' }),
  fc.constant<Action>({ type: 'skipNext' }),
  fc.record({ type: fc.constant('skipToIndex' as const), index: indexArb }),
);

interface IdCounter {
  id: number;
}

function runAction(action: Action, nextIdRef: IdCounter) {
  const s = testQueue.getState();
  switch (action.type) {
    case 'enqueue':
      s.enqueue(track(`n${nextIdRef.id++}`));
      return;
    case 'playNext':
      s.playNext(track(`n${nextIdRef.id++}`));
      return;
    case 'reorder':
      s.reorderQueue(action.from, action.to);
      return;
    case 'remove':
      s.removeFromQueue(action.index);
      return;
    case 'clearUpcoming':
      s.clearUpcoming();
      return;
    case 'toggleShuffle':
      s.toggleShuffle();
      return;
    case 'cycleRepeat':
      s.cycleRepeatMode();
      return;
    case 'skipNext':
      s.skipToNext();
      return;
    case 'skipToIndex':
      s.skipToIndex(action.index);
      return;
  }
}

describe('law: playOrder is always an index permutation over tracks', () => {
  it('holds after every action in a random sequence, over a random starting Queue', () => {
    fc.assert(
      fc.property(
        fc.integer({ min: 0, max: 6 }),
        fc.array(actionArb, { maxLength: 40 }),
        (initialCount, actions) => {
          testQueue.setState(INITIAL_STATE, true);
          const seed = Array.from({ length: initialCount }, (_, i) => track(`seed${i}`));
          testQueue.getState().loadQueue(seed, initialCount > 0 ? 0 : -1, null);
          const nextIdRef = { id: 0 };

          for (const action of actions) {
            runAction(action, nextIdRef);

            const state = testQueue.getState();
            expect([...state.playOrder].sort((a, b) => a - b)).toEqual(
              identity(state.tracks.length),
            );
            expect(state.currentIndex).toBeGreaterThanOrEqual(-1);
            expect(state.currentIndex).toBeLessThanOrEqual(state.playOrder.length - 1);
            expect(orderedQueueTracks(state)).toHaveLength(state.playOrder.length);
          }
        },
      ),
      { numRuns: 300 },
    );
  });

  it.each<[string, number, Action[]]>([
    ['reorder alone on a two-track queue', TWO_TRACKS, [{ type: 'reorder', from: 0, to: 1 }]],
    [
      'enqueue then reorder the newly appended entry to the front',
      1,
      [{ type: 'enqueue' }, { type: 'reorder', from: 1, to: 0 }],
    ],
    [
      'remove the current Track then reorder what remains',
      THREE_TRACKS,
      [
        { type: 'remove', index: 0 },
        { type: 'reorder', from: 0, to: 1 },
      ],
    ],
    [
      'play-next a Track, advance onto it, then clear what is upcoming behind it',
      THREE_TRACKS,
      [{ type: 'playNext' }, { type: 'skipNext' }, { type: 'clearUpcoming' }],
    ],
    [
      'shuffle, then remove the playing Track, then playNext',
      FOUR_TRACKS,
      [{ type: 'toggleShuffle' }, { type: 'remove', index: 0 }, { type: 'playNext' }],
    ],
  ])('worked example: %s', (_label, initialCount, actions) => {
    testQueue.setState(INITIAL_STATE, true);
    const seed = Array.from({ length: initialCount }, (_, i) => track(`seed${i}`));
    testQueue.getState().loadQueue(seed, initialCount > 0 ? 0 : -1, null);
    const nextIdRef = { id: 0 };

    for (const action of actions) {
      runAction(action, nextIdRef);

      const state = testQueue.getState();
      expect([...state.playOrder].sort((a, b) => a - b)).toEqual(identity(state.tracks.length));
      expect(state.currentIndex).toBeGreaterThanOrEqual(-1);
      expect(state.currentIndex).toBeLessThanOrEqual(state.playOrder.length - 1);
      expect(orderedQueueTracks(state)).toHaveLength(state.playOrder.length);
    }
  });
});
