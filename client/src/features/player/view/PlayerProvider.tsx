import { createContext, use, useMemo } from 'react';
import type { ReactElement, ReactNode } from 'react';

import type { PlayerStores } from '@features/player/core/playerStores';
import type { NativePlayback, PlayerNavigation } from '@features/player/ports/ports';

interface PlayerContextValue {
  native: NativePlayback;
  navigation: PlayerNavigation;
  stores: PlayerStores;
}

const PlayerContext = createContext<PlayerContextValue | null>(null);

interface PlayerProviderProps {
  native: NativePlayback;
  navigation: PlayerNavigation;
  stores: PlayerStores;
  children: ReactNode;
}

export function PlayerProvider({
  native,
  navigation,
  stores,
  children,
}: PlayerProviderProps): ReactElement {
  const value = useMemo(() => ({ native, navigation, stores }), [native, navigation, stores]);
  return <PlayerContext.Provider value={value}>{children}</PlayerContext.Provider>;
}

function usePlayerContext(): PlayerContextValue {
  const value = use(PlayerContext);
  if (value === null) throw new Error('no player provided: mount PlayerProvider');
  return value;
}

export function useNativePlayback(): NativePlayback {
  return usePlayerContext().native;
}

export function usePlayerNavigation(): PlayerNavigation {
  return usePlayerContext().navigation;
}

export function usePlayerStores(): PlayerStores {
  return usePlayerContext().stores;
}
