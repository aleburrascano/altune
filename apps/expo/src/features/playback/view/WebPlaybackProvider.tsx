import { useEffect, useState, type ReactNode } from 'react';

import { PlaybackContext } from '@features/playback/view/usePlayback';
import type { PlaybackContextValue } from '@features/playback/ports/ports';
import type { PlaybackState } from '@shared/catalog';
import { useSessionLifecycle, type SessionLifecycle } from '@shared/session';
import { appLoadedAt, wallNow } from '@shared/timing';

import { derivePlaybackState } from '@features/playback/core/derivePlaybackState';
import { useMediaSession } from '@features/playback/view/useMediaSession';
import {
  advanceOnEnded,
  endForSignOut,
  markRecovered,
  noteSourceReady,
  reportMediaError,
  stopPlayer,
} from '@features/playback/core/webLoad';
import {
  createWebAudioPlayer,
  IDLE_PLAYBACK,
  syncPhase,
  type WebAudioPlayer,
  type WebPlayback,
} from '@features/playback/core/webPlayer';
import { createWebControls } from '@features/playback/core/createWebControls';
import { bindAudioVolume, type PlaybackVolumeStore } from '@features/playback/core/playbackVolume';
import {
  usePlaybackPort,
  usePlayerQueue,
  usePlayerStores,
} from '@features/playback/view/PlayerProvider';
import { secondsToMs } from '@features/playback/core/time';
import { createPlayStartTracker } from '@features/playback/core/playStartTrace';
import { useAuthServices } from '@shared/auth';
import { useTelemetry } from '@shared/telemetry';

const PHASE_EVENTS = ['play', 'waiting', 'seeked'];

function createAudioElement(): HTMLAudioElement {
  return new Audio();
}

function audioEventListeners(player: WebAudioPlayer): Record<string, () => void> {
  function sync(): void {
    syncPhase(player);
  }
  return {
    ...Object.fromEntries(PHASE_EVENTS.map((type) => [type, sync])),
    loadeddata: () => noteSourceReady(player),
    canplay: () => noteSourceReady(player),
    playing: () => markRecovered(player),
    ended: () => advanceOnEnded(player),
    pause: () => {
      player.playStart.noteNotPlaying();
      sync();
    },
    timeupdate: () => {
      const positionMs = secondsToMs(player.audio.currentTime);
      player.playStart.noteProgress(positionMs);
      player.update({ positionMs });
    },
    durationchange: () => player.update({ durationMs: secondsToMs(player.audio.duration) }),
    error: () => reportMediaError(player),
  };
}

function listenToAudio(player: WebAudioPlayer): () => void {
  const listeners = Object.entries(audioEventListeners(player));
  for (const [type, listener] of listeners) player.audio.addEventListener(type, listener);
  return () => {
    for (const [type, listener] of listeners) player.audio.removeEventListener(type, listener);
  };
}

function stateOf(playback: WebPlayback): PlaybackState {
  return derivePlaybackState(playback);
}

function attachPlayer(
  player: WebAudioPlayer,
  volume: PlaybackVolumeStore,
  session: SessionLifecycle,
): () => void {
  const stopListening = listenToAudio(player);
  const stopVolume = bindAudioVolume(player.audio, volume);
  const unregisterSignOut = session.onSignOut(() => endForSignOut(player));
  return () => {
    unregisterSignOut();
    stopListening();
    stopVolume();
    stopPlayer(player);
  };
}

function useWebPlayback(
  createAudio: () => HTMLAudioElement,
  now: () => number,
): PlaybackContextValue {
  const [playback, setPlayback] = useState<WebPlayback>(IDLE_PLAYBACK);
  const queue = usePlayerQueue().store;
  const port = usePlaybackPort();
  const { health, volume } = usePlayerStores();
  const telemetry = useTelemetry();
  const { source } = useAuthServices();
  const [player] = useState(() =>
    createWebAudioPlayer(
      createAudio(),
      setPlayback,
      now,
      queue,
      port,
      health,
      createPlayStartTracker(health, telemetry, now, {
        launchedAt: appLoadedAt(),
        isSessionRenewing: () => source.isRenewing(),
      }),
    ),
  );
  const [controls] = useState(() => createWebControls(player));
  const session = useSessionLifecycle();
  useEffect(() => attachPlayer(player, volume, session), [player, volume, session]);
  return { ...stateOf(playback), ...controls };
}

interface WebPlaybackProviderProps {
  children: ReactNode;
  createAudio?: () => HTMLAudioElement;
  now?: () => number;
}

export function WebPlaybackProvider({
  children,
  createAudio = createAudioElement,
  now = wallNow,
}: WebPlaybackProviderProps): ReactNode {
  const value = useWebPlayback(createAudio, now);
  useMediaSession(value);
  return <PlaybackContext.Provider value={value}>{children}</PlaybackContext.Provider>;
}
