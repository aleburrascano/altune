import { createContext, useContext, useSyncExternalStore } from 'react';
import type { ReactNode } from 'react';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';

const PlayerContext = createContext<Player | null>(null);

interface PlayerProviderProps {
  player: Player;
  children: ReactNode;
}

export function PlayerProvider({ player, children }: PlayerProviderProps) {
  return <PlayerContext.Provider value={player}>{children}</PlayerContext.Provider>;
}

export function usePlayer(): Player {
  const player = useContext(PlayerContext);
  if (player === null) throw new Error('usePlayer needs a PlayerProvider above it');
  return player;
}

export function usePlayerSnapshot(): PlayerSnapshot {
  const player = usePlayer();
  return useSyncExternalStore(player.subscribe, player.getSnapshot);
}
