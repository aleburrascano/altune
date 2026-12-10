import type { PropsWithChildren } from 'react';
import { renderHook } from '@testing-library/react-native';

import { useAuthLinkHost } from '@features/account/view/auth/useLinkHost';
import { TestServices } from '@testing/test/services';

describe('useAuthLinkHost', () => {
  it('builds the link host from the device the provider was given', () => {
    function wrapper({ children }: PropsWithChildren) {
      return <TestServices>{children}</TestServices>;
    }

    const { result } = renderHook(() => useAuthLinkHost(), { wrapper });

    expect(result.current).toEqual({ scheme: 'altune://', origin: null });
  });

  it('throws naming the missing device provider when none is mounted', () => {
    expect(() => renderHook(() => useAuthLinkHost())).toThrow('DeviceProvider');
  });
});
