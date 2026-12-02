import { useQueuePlayback, useQueueStore } from '@features/player/view/usePlayerQueue';
import { shouldRestartOnPrevious } from '@features/player/core/restartOnPrevious';
import { usePlayback } from '@features/player/view/usePlayback';
import type { PlaybackContextValue } from '@features/player/ports/ports';
import { statusFlagsOf } from '@features/player/core/playerStatus';

function useQueueTransportState() {
  const { skipToNext, skipToPrevious, toggleShuffle, cycleRepeatMode } =
    useQueuePlayback(usePlayback());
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

function makeOnPlayPause(playback: PlaybackContextValue, isPlaying: boolean, isEnded: boolean) {
  if (isEnded) return () => restart(playback);
  if (isPlaying) return playback.pause;
  return playback.resume;
}

export function usePlaybackTransport() {
  const playback = usePlayback();
  const queue = useQueueTransportState();
  const { isPlaying, isEnded, isError } = statusFlagsOf(playback.status);
  const onPrevious = makeOnPrevious(playback, queue.skipToPrevious);
  const onPlayPause = makeOnPlayPause(playback, isPlaying, isEnded);

  return { ...playback, ...queue, isPlaying, isEnded, isError, onPrevious, onPlayPause };
}
