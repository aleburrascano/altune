import TrackPlayer from 'react-native-track-player';
import { fakeOf, mockOf } from '@testing/typedDoubles';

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

export interface TrackPlayerDouble {
  reset(): void;
  failNext(method: string, error?: unknown): void;
  answer(method: string, value: unknown): void;
  setState(state: string): void;
  setProgress(next: { position?: number; duration?: number; buffered?: number }): void;
  emit(event: string, payload?: unknown): void;
  calls(method: string): unknown[][];
}

function isTrackPlayerDouble(value: unknown): value is TrackPlayerDouble {
  return typeof value === 'object' && value !== null && 'failNext' in value && 'calls' in value;
}

function trackPlayerDoubleOf(module: unknown): TrackPlayerDouble {
  const candidate: unknown = Reflect.get(Object(module), '__player');
  if (isTrackPlayerDouble(candidate)) return candidate;
  throw new Error('react-native-track-player is not the jest double');
}

export const trackPlayerDouble = trackPlayerDoubleOf(jest.requireMock('react-native-track-player'));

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

export const trackPlayerMocks = new Proxy<TrackPlayerMocks>(Object.create(null), {
  get: (_target, name) => mockOf(Reflect.get(TrackPlayer, name)),
});
