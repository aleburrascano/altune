import { createContext, use, useMemo } from 'react';
import type { ReactElement, ReactNode } from 'react';

import type { PlayerStores } from '@features/player/core/playerStores';
import type {
  NativePlayback,
  PlaybackPort,
  PlayerNavigation,
  PlayerQueue,
} from '@features/player/ports/ports';

interface PlayerContextValue {
  port: PlaybackPort;
  native: NativePlayback;
  navigation: PlayerNavigation;
  stores: PlayerStores;
  queue: PlayerQueue;
}

const PlayerContext = createContext<PlayerContextValue | null>(null);

interface PlayerProviderProps {
  port: PlaybackPort;
  native: NativePlayback;
  navigation: PlayerNavigation;
  stores: PlayerStores;
  queue: PlayerQueue;
  children: ReactNode;
}

export function PlayerProvider({
  port,
  native,
  navigation,
  stores,
  queue,
  children,
}: PlayerProviderProps): ReactElement {
  const value = useMemo(
    () => ({ port, native, navigation, stores, queue }),
    [port, native, navigation, stores, queue],
  );
  return <PlayerContext.Provider value={value}>{children}</PlayerContext.Provider>;
}

function usePlayerContext(): PlayerContextValue {
  const value = use(PlayerContext);
  if (value === null) throw new Error('no player provided: mount PlayerProvider');
  return value;
}

export function usePlaybackPort(): PlaybackPort {
  return usePlayerContext().port;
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

export function usePlayerQueue(): PlayerQueue {
  return usePlayerContext().queue;
}
