import type { PropsWithChildren } from 'react';
import { renderHook } from '@testing-library/react-native';

import { DeviceProvider, useDevice } from '@shared/device';
import { testDevice } from '@testing/test/services';

describe('useDevice', () => {
  it('returns the device the provider was given', () => {
    function wrapper({ children }: PropsWithChildren) {
      return <DeviceProvider device={testDevice}>{children}</DeviceProvider>;
    }

    const { result } = renderHook(() => useDevice(), { wrapper });

    expect(result.current).toBe(testDevice);
  });

  it('throws naming the missing provider when none is mounted', () => {
    expect(() => renderHook(() => useDevice())).toThrow('DeviceProvider');
  });
});
