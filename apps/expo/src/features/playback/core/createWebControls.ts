import { shouldRestartOnPrevious } from '@features/playback/core/restartOnPrevious';
import type { PlaybackControls } from '@features/playback/ports/ports';
import type { PlaybackTrack } from '@shared/catalog';
import {
  loadIfPresent,
  loadTrack,
  playAudio,
  represignAndResume,
  stopPlayer,
} from '@features/playback/core/web/load';
import { msToSeconds, secondsToMs } from '@features/playback/core/time';
import {
  isSourceStale,
  type LoadOptions,
  type WebAudioPlayer,
} from '@features/playback/core/web/player';
import { prefetchNextTrack } from '@features/playback/core/web/presign';

function resumeAudio(player: WebAudioPlayer): void {
  if (player.audio.src === '') return;
  if (isSourceStale(player)) {
    const startPositionMs = secondsToMs(player.audio.currentTime);
    void represignAndResume(player, { autoplay: true, startPositionMs });
    return;
  }
  playAudio(player);
}

function seekAudio(player: WebAudioPlayer, positionMs: number): void {
  if (isSourceStale(player)) {
    void represignAndResume(player, {
      autoplay: !player.audio.paused,
      startPositionMs: positionMs,
    });
    return;
  }
  player.audio.currentTime = msToSeconds(positionMs);
}

function setAudioRate(audio: HTMLAudioElement, rate: number): void {
  audio.playbackRate = rate;
  audio.defaultPlaybackRate = rate;
}

function playWithoutQueue(player: WebAudioPlayer, track: PlaybackTrack): Promise<void> {
  player.queue.getState().clearQueue();
  return loadTrack(player, track, { trigger: 'play' });
}

function tappedLoad(
  player: WebAudioPlayer,
  track: PlaybackTrack | null | undefined,
  options?: LoadOptions,
): Promise<void> {
  return loadIfPresent(player, track, { ...options, trigger: 'queue' });
}

function loadControls(
  player: WebAudioPlayer,
): Pick<PlaybackControls, 'play' | 'startQueue' | 'retry'> {
  return {
    play: (track) => playWithoutQueue(player, track),
    startQueue: (ordered, startIndex, options) => tappedLoad(player, ordered[startIndex], options),
    retry: () => void tappedLoad(player, player.lastTrack),
  };
}

type TransportControls = Pick<PlaybackControls, 'pause' | 'resume' | 'seekTo' | 'setRate' | 'stop'>;

function transportControls(player: WebAudioPlayer): TransportControls {
  return {
    pause: () => player.audio.pause(),
    resume: () => resumeAudio(player),
    seekTo: (positionMs) => seekAudio(player, positionMs),
    setRate: (rate) => setAudioRate(player.audio, rate),
    stop: () => stopPlayer(player),
  };
}

function skipToPreviousOrRestart(player: WebAudioPlayer): Promise<void> {
  if (shouldRestartOnPrevious(secondsToMs(player.audio.currentTime))) {
    seekAudio(player, 0);
    return Promise.resolve();
  }
  return tappedLoad(player, player.queue.getState().skipToPrevious());
}

function skipControls(
  player: WebAudioPlayer,
): Pick<PlaybackControls, 'skipNext' | 'skipPrevious' | 'skipToQueueIndex'> {
  return {
    skipNext: () => tappedLoad(player, player.queue.getState().skipToNext()),
    skipPrevious: () => skipToPreviousOrRestart(player),
    skipToQueueIndex: () => tappedLoad(player, player.queue.getState().currentTrack()),
  };
}

function onQueueEdited(player: WebAudioPlayer): Promise<void> {
  void prefetchNextTrack(player);
  return Promise.resolve();
}

type QueueEditControls = Pick<
  PlaybackControls,
  'reorderUpcoming' | 'appendToQueue' | 'insertNext' | 'removeQueueIndex'
>;

function queueEditControls(player: WebAudioPlayer): QueueEditControls {
  function onEdit(): Promise<void> {
    return onQueueEdited(player);
  }
  return {
    reorderUpcoming: onEdit,
    appendToQueue: onEdit,
    insertNext: onEdit,
    removeQueueIndex: onEdit,
  };
}

export function createWebControls(player: WebAudioPlayer): PlaybackControls {
  return {
    ...loadControls(player),
    ...transportControls(player),
    ...skipControls(player),
    ...queueEditControls(player),
  };
}
