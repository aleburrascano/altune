import type { ReactElement } from 'react';

import type { ShortcutPlayback } from '@shared/ui';

interface PlaybackShortcutsProps {
  usePlayback: () => ShortcutPlayback;
}

export function SystemNavigationBar(_props: { scheme: 'light' | 'dark' }): ReactElement | null {
  return null;
}

export function PlaybackShortcuts(_props: PlaybackShortcutsProps): null {
  return null;
}

export function TabsTitle(_props: { pathname: string }): ReactElement | null {
  return null;
}
