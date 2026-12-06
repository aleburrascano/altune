import type { PropsWithChildren } from 'react';
import { renderHook } from '@testing-library/react-native';

import { DialogsProvider, useDialogs } from '@shared/ui';
import { recordDialogs } from '@testing/recordDialogs';

describe('useDialogs', () => {
  it('returns the dialogs the provider was given', () => {
    const dialogs = recordDialogs();
    function wrapper({ children }: PropsWithChildren) {
      return <DialogsProvider dialogs={dialogs}>{children}</DialogsProvider>;
    }

    const { result } = renderHook(() => useDialogs(), { wrapper });
    result.current.alert('Title', 'Message');

    expect(dialogs.alerts).toEqual([['Title', 'Message']]);
  });

  it('throws naming the missing provider when none is mounted', () => {
    expect(() => renderHook(() => useDialogs())).toThrow('DialogsProvider');
  });
});
