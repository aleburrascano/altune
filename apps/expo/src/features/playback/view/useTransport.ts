import { useQueuePlayback, useQueueStore } from '@features/playback/view/queue/usePlayerQueue';
import { shouldRestartOnPrevious } from '@features/playback/core/restartOnPrevious';
import { usePlayback } from '@features/playback/view/usePlayback';
import type { PlaybackContextValue } from '@features/playback/ports/ports';
import { statusFlagsOf } from '@features/playback/core/playerStatus';

function useQueueTransportState() {
  const { skipToNext, skipToPrevious, toggleShuffle, cycleRepeatMode } = useQueuePlayback(
    usePlayback(),
  );
  const shuffled = useQueueStore((s) => s.shuffled);
  const repeatMode = useQueueStore((s) => s.repeatMode);
  const hasNext = useQueueStore((s) => s.hasNext());
  const hasPrevious = useQueueStore((s) => s.hasPrevious());
  return {
    skipToNext,
    skipToPrevious,
    toggleShuffle,
    cycleRepeatMode,
    shuffled,
    repeatMode,
    hasNext,
    hasPrevious,
  };
}

function makeOnPrevious(playback: PlaybackContextValue, skipToPrevious: () => void) {
  return () => {
    if (shouldRestartOnPrevious(playback.positionMs)) {
      playback.seekTo(0);
    } else {
      skipToPrevious();
    }
  };
}

function restart(playback: PlaybackContextValue) {
  playback.seekTo(0);
  playback.resume();
}

function makeOnPlayPause(playback: PlaybackContextValue) {
  if (playback.status === 'ended') return () => restart(playback);
  if (playback.status === 'playing') return () => playback.pause();
  return playback.resume;
}

export function usePlaybackTransport() {
  const playback = usePlayback();
  const queue = useQueueTransportState();
  const { isPlaying, isEnded, isError } = statusFlagsOf(playback.status);
  const onPrevious = makeOnPrevious(playback, queue.skipToPrevious);
  const onPlayPause = makeOnPlayPause(playback);

  return { ...playback, ...queue, isPlaying, isEnded, isError, onPrevious, onPlayPause };
}
