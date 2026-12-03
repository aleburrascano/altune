import { act, renderHook } from '@testing-library/react-native';
import { Event, State } from 'react-native-track-player';

import { usePhase, useTransitions, type PlaybackPhase } from '@shared/trackPlayer';
import { trackPlayerDoubleOf } from '@testing/fakes/trackPlayerDoubleOf';

type PlaybackTransition = Parameters<Parameters<typeof useTransitions>[0]>[0];

const __player = trackPlayerDoubleOf(jest.requireMock('react-native-track-player'));

describe('usePhase', () => {
  it.each<[string, string | undefined, PlaybackPhase]>([
    ['playing', State.Playing, 'playing'],
    ['buffering', State.Buffering, 'loading'],
    ['loading', State.Loading, 'loading'],
    ['ended', State.Ended, 'ended'],
    ['paused', State.Paused, 'paused'],
    ['no state reported yet', undefined, 'paused'],
  ])('reads a %s player as %s', (_label, state, expected) => {
    __player.setState(state);

    const { result } = renderHook(() => usePhase());

    expect(result.current).toBe(expected);
  });
});

describe('useTransitions', () => {
  function collect(): PlaybackTransition[] {
    const seen: PlaybackTransition[] = [];
    renderHook(() => useTransitions((transition) => seen.push(transition)));
    return seen;
  }

  it('reports a track change with where the last track stopped', () => {
    const seen = collect();

    act(() => {
      __player.emit(Event.PlaybackActiveTrackChanged, {
        type: Event.PlaybackActiveTrackChanged,
        lastIndex: 2,
        lastPosition: 31,
        lastTrack: { duration: 180 },
      });
    });

    expect(seen).toEqual([
      {
        kind: 'trackChanged',
        lastIndex: 2,
        lastPositionSeconds: 31,
        lastTrackDurationSeconds: 180,
      },
    ]);
  });

  it('reports the end of the queue with its index and position', () => {
    const seen = collect();

    act(() => {
      __player.emit(Event.PlaybackQueueEnded, {
        type: Event.PlaybackQueueEnded,
        track: 4,
        position: 12,
      });
    });

    expect(seen).toEqual([{ kind: 'queueEnded', index: 4, positionSeconds: 12 }]);
  });
});
