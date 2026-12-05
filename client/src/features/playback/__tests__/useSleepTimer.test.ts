import { testStores, withNativePlayback } from '@features/playback/__tests__/fakes';
import { renderHook as renderHookBare } from '@testing-library/react-native';

import { useSleepOptions } from '@features/playback/view/useSleepTimer';

const SLEEP_MINUTES = 30;

const T0 = 1_700_000_000_000;
const ONE_MIN_MS = 60_000;
const THIRTY_MIN_MS = SLEEP_MINUTES * ONE_MIN_MS;

const TEN_MIN_MS = 600_000;

function minutesLeftAt(now: number): string {
  jest.useFakeTimers({ now });
  return renderHookBare(() => useSleepOptions(), { wrapper: withNativePlayback }).result.current
    .valueLabel;
}

afterEach(() => {
  testStores().sleep.getState().cancel();
  jest.useRealTimers();
});

describe('sleep-timer write path with an injected clock', () => {
  it('bakes the injected now into endsAt and reads it back down to expiry', () => {
    testStores().sleep.getState().start(SLEEP_MINUTES, T0);

    expect(testStores().sleep.getState().endsAt).toBe(T0 + THIRTY_MIN_MS);
    expect(minutesLeftAt(T0)).toBe('30 min left');
    expect(minutesLeftAt(T0 + TEN_MIN_MS)).toBe('20 min left');
    expect(minutesLeftAt(T0 + THIRTY_MIN_MS)).toBe('0 min left');
    expect(minutesLeftAt(T0 + THIRTY_MIN_MS + ONE_MIN_MS)).toBe('0 min left');
  });
});
