import { NavigationBar } from 'expo-navigation-bar';
import type { ReactElement } from 'react';

import type { SystemNavigationBarProps, TabsTitleProps } from '@/mobile/view/platformExtrasProps';

export function SystemNavigationBar({ scheme }: SystemNavigationBarProps): ReactElement | null {
  return <NavigationBar style={scheme === 'dark' ? 'light' : 'dark'} />;
}

export function PlaybackShortcuts(): null {
  return null;
}

export function TabsTitle(_props: TabsTitleProps): ReactElement | null {
  return null;
}
