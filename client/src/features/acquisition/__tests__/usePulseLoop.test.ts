import { Animated } from 'react-native';

import { renderHook } from '@testing-library/react-native';

import { usePulseLoop } from '@features/acquisition/view/usePulseLoop';

const RESTING_OPACITY = 0.5;

describe('usePulseLoop', () => {
  it('starts the loop on the given value and stops it once on unmount', () => {
    const pulse = new Animated.Value(RESTING_OPACITY);
    const stop = jest.fn();
    const start = jest.fn(() => stop);

    const { unmount } = renderHook(() => usePulseLoop(pulse, start));

    expect(start).toHaveBeenCalledTimes(1);
    expect(start).toHaveBeenCalledWith(pulse);
    expect(stop).not.toHaveBeenCalled();

    unmount();

    expect(stop).toHaveBeenCalledTimes(1);
  });
});
