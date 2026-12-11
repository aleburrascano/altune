import { MiniPlayer } from '@features/playback/view/MiniPlayer';
import { NowPlaying } from '@features/playback/view/NowPlaying';
import { usePlayer, usePlayerSnapshot } from '@features/playback/view/PlayerProvider';
import { useShortcuts } from '@features/playback/view/useShortcuts';
import { useDevicePrefs } from '@shared/devicePrefs';
import { useCallback, useState } from 'react';

export function PlayerBar() {
  const player = usePlayer();
  const snapshot = usePlayerSnapshot();
  const [open, setOpen] = useState(false);
  const openQueue = useCallback(() => {
    setOpen(true);
  }, []);
  const { shortcuts } = useDevicePrefs();
  useShortcuts(player, openQueue, shortcuts);
  return (
    <>
      <MiniPlayer snapshot={snapshot} actions={player} onOpen={openQueue} />
      {open && (
        <NowPlaying
          snapshot={snapshot}
          actions={player}
          shortcuts={shortcuts}
          onClose={() => {
            setOpen(false);
          }}
        />
      )}
    </>
  );
}
