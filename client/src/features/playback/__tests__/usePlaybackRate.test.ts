import { testStores, playerContext } from '@features/playback/__tests__/fakes';
import { renderHook } from '@testing-library/react-native';
import React from 'react';

import { PlaybackContext } from '@features/playback/view/usePlayback';
import { makeIdlePlayback } from '@testing/factories';

import { PLAYBACK_RATES } from '@features/playback/core/playbackRateStore';
import { useSpeedOptions } from '@features/playback/view/usePlaybackRate';

const FAST_RATE = 1.5;

const WithPlayer = playerContext();

interface ProviderProps {
  children: React.ReactNode;
}

function chipLabelAt(rate: number): string {
  testStores().rate.setState({ rate });
  const playback = makeIdlePlayback();
  function Wrapper({ children }: ProviderProps): React.ReactElement {
    return React.createElement(
      WithPlayer,
      null,
      React.createElement(PlaybackContext.Provider, { value: playback }, children),
    );
  }
  return renderHook(() => useSpeedOptions(), { wrapper: Wrapper }).result.current.valueLabel;
}

afterEach(() => {
  testStores().rate.setState({ rate: 1 });
});

describe('rateLabel — the chip label for a playback rate', () => {
  it('renders each offered rate with a trailing multiplier sign', () => {
    expect(PLAYBACK_RATES.map(chipLabelAt)).toEqual([
      '0.75×',
      '1×',
      '1.25×',
      '1.5×',
      '1.75×',
      '2×',
    ]);
  });
});

describe('usePlaybackRateStore — the selected rate', () => {
  it('defaults to normal speed', () => {
    expect(testStores().rate.getState().rate).toBe(1);
  });

  it('replaces the rate when a new one is set', () => {
    testStores().rate.getState().setRate(FAST_RATE);

    expect(testStores().rate.getState().rate).toBe(FAST_RATE);
  });
});
