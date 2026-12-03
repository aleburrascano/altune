import TrackPlayer from 'react-native-track-player';
import { trackPlayerDoubleOf } from '@testing/fakes/trackPlayerDoubleOf';
import { fakeOf, mockOf, trusted } from '@testing/typedDoubles';

export type TrackPlayerMethod =
  | 'add'
  | 'getQueue'
  | 'getActiveTrack'
  | 'getActiveTrackIndex'
  | 'getProgress'
  | 'load'
  | 'pause'
  | 'play'
  | 'remove'
  | 'removeUpcomingTracks'
  | 'reset'
  | 'seekTo'
  | 'skip'
  | 'skipToNext'
  | 'skipToPrevious';

export type TrackPlayerMocks = Record<TrackPlayerMethod, jest.Mock>;

export const trackPlayerDouble = trackPlayerDoubleOf(jest.requireMock('react-native-track-player'));

export function listenerFor(event: string): (payload?: unknown) => void {
  const registration = trackPlayerDouble.calls('addEventListener').find(([name]) => name === event);
  const listener = registration?.[1];
  if (typeof listener !== 'function') throw new Error(`no ${event} listener was registered`);
  return (payload) => {
    Reflect.apply(listener, undefined, [payload]);
  };
}

export interface AddedTrack {
  id: string;
  url: string;
  headers?: Record<string, string>;
}

function isAddedTrack(value: unknown): value is AddedTrack {
  return (
    typeof value === 'object' &&
    value !== null &&
    typeof Reflect.get(value, 'id') === 'string' &&
    typeof Reflect.get(value, 'url') === 'string'
  );
}

export function addCalls(): AddedTrack[][] {
  return trackPlayerDouble
    .calls('add')
    .map(([arg]) => (Array.isArray(arg) ? arg : [arg]).filter(isAddedTrack));
}

export function addedTracks(): AddedTrack[] {
  return addCalls().flat();
}

export function lastAddCall(): AddedTrack[] {
  return addCalls().at(-1) ?? [];
}

export function fakeSubscription(
  remove: jest.Mock = jest.fn(),
): ReturnType<typeof TrackPlayer.addEventListener> {
  return fakeOf<ReturnType<typeof TrackPlayer.addEventListener>>({ remove });
}

export const trackPlayerMocks = new Proxy<TrackPlayerMocks>(
  trusted<TrackPlayerMocks>(Object.create(null)),
  {
    get: (_target, name) => mockOf(Reflect.get(TrackPlayer, name)),
  },
);
