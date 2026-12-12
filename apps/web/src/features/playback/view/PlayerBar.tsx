import { MiniPlayer } from '@features/playback/view/MiniPlayer';
import type { NowPlayingView } from '@features/playback/view/NowPlaying';
import { NowPlaying } from '@features/playback/view/NowPlaying';
import { usePlayer, usePlayerSnapshot } from '@features/playback/view/PlayerProvider';
import { useShortcuts } from '@features/playback/view/useShortcuts';
import { useDevicePrefs } from '@shared/devicePrefs';
import { useCallback, useState } from 'react';

export function PlayerBar() {
  const player = usePlayer();
  const snapshot = usePlayerSnapshot();
  const [open, setOpen] = useState<NowPlayingView | null>(null);
  const openPlayer = useCallback(() => {
    setOpen('player');
  }, []);
  const openQueue = useCallback(() => {
    setOpen('queue');
  }, []);
  const { shortcuts } = useDevicePrefs();
  useShortcuts(player, openQueue, shortcuts);
  return (
    <>
      <MiniPlayer snapshot={snapshot} actions={player} onOpen={openPlayer} />
      {open !== null && (
        <NowPlaying
          key={open}
          snapshot={snapshot}
          actions={player}
          shortcuts={shortcuts}
          startOn={open}
          onClose={() => {
            setOpen(null);
          }}
        />
      )}
    </>
  );
}
