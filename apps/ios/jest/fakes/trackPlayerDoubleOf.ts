export interface TrackPlayerDouble {
  reset(): void;
  failNext(method: string, error?: unknown): void;
  answer(method: string, value: unknown): void;
  setState(state: string | undefined): void;
  setProgress(next: { position?: number; duration?: number; buffered?: number }): void;
  emit(event: string, payload?: unknown): void;
  calls(method: string): unknown[][];
}

function isTrackPlayerDouble(value: unknown): value is TrackPlayerDouble {
  return typeof value === 'object' && value !== null && 'failNext' in value && 'calls' in value;
}

export function trackPlayerDoubleOf(module: unknown): TrackPlayerDouble {
  const candidate: unknown = Reflect.get(Object(module), '__player');
  if (isTrackPlayerDouble(candidate)) return candidate;
  throw new Error('react-native-track-player is not the jest double');
}
