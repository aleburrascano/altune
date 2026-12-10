import { createContext, useContext, useSyncExternalStore } from 'react';
import type { ReactNode } from 'react';
import type { LyricsPort } from '@features/playback/ports/playbackPorts';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';

const PlayerContext = createContext<Player | null>(null);
const LyricsContext = createContext<LyricsPort | null>(null);

interface PlayerProviderProps {
  player: Player;
  lyrics: LyricsPort;
  children: ReactNode;
}

export function PlayerProvider({ player, lyrics, children }: PlayerProviderProps) {
  return (
    <PlayerContext.Provider value={player}>
      <LyricsContext.Provider value={lyrics}>{children}</LyricsContext.Provider>
    </PlayerContext.Provider>
  );
}

export function usePlayer(): Player {
  const player = useContext(PlayerContext);
  if (player === null) throw new Error('usePlayer needs a PlayerProvider above it');
  return player;
}

export function useLyricsPort(): LyricsPort {
  const lyrics = useContext(LyricsContext);
  if (lyrics === null) throw new Error('useLyricsPort needs a PlayerProvider above it');
  return lyrics;
}

export function usePlayerSnapshot(): PlayerSnapshot {
  const player = usePlayer();
  return useSyncExternalStore(player.subscribe, player.getSnapshot);
}
