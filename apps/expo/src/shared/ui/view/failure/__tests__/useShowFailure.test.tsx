import type { PropsWithChildren } from 'react';
import { renderHook } from '@testing-library/react-native';

import { useShowFailure } from '@shared/ui';
import { recordDialogs } from '@testing/recordDialogs';
import { TestServices } from '@testing/test/services';

describe('useShowFailure', () => {
  it('shows the alert through the dialogs the provider was given', () => {
    const dialogs = recordDialogs();
    function wrapper({ children }: PropsWithChildren) {
      return <TestServices dialogs={dialogs}>{children}</TestServices>;
    }

    const { result } = renderHook(() => useShowFailure(), { wrapper });
    result.current({ surface: 'test.surface', title: 'Oops', message: 'Nope' });

    expect(dialogs.alerts).toEqual([['Oops', 'Nope']]);
  });

  it('throws when no telemetry provider is mounted', () => {
    expect(() => renderHook(() => useShowFailure())).toThrow('Provider');
  });
});
