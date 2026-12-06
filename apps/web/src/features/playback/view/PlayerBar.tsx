import { useCallback, useState } from 'react';
import { MiniPlayer } from '@features/playback/view/MiniPlayer';
import { NowPlaying } from '@features/playback/view/NowPlaying';
import { usePlayer, usePlayerSnapshot } from '@features/playback/view/PlayerProvider';
import { useShortcuts } from '@features/playback/view/useShortcuts';

export function PlayerBar() {
  const player = usePlayer();
  const snapshot = usePlayerSnapshot();
  const [open, setOpen] = useState(false);
  const openQueue = useCallback(() => {
    setOpen(true);
  }, []);
  useShortcuts(player, openQueue);
  return (
    <>
      <MiniPlayer snapshot={snapshot} actions={player} onOpen={openQueue} />
      {open && (
        <NowPlaying
          snapshot={snapshot}
          actions={player}
          onClose={() => {
            setOpen(false);
          }}
        />
      )}
    </>
  );
}
