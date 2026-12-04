import type { ReactElement, ReactNode } from 'react';

import { PlaybackContext } from '@features/playback/view/usePlayback';
import type { makeIdlePlayback } from '@testing/factories';

interface TestPlaybackProviderProps {
  value: ReturnType<typeof makeIdlePlayback>;
  children: ReactNode;
}

export function TestPlaybackProvider({ value, children }: TestPlaybackProviderProps): ReactElement {
  return <PlaybackContext.Provider value={value}>{children}</PlaybackContext.Provider>;
}
