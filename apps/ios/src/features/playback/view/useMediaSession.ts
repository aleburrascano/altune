import { useEffect, useRef } from 'react';

import type { PlaybackContextValue } from '@features/playback/ports/ports';
import type { PlaybackTrack } from '@shared/catalog';
import { wallNow } from '@shared/timing';
import { useStore } from 'zustand';
import { usePlayerStores } from '@features/playback/view/PlayerProvider';
import { warnPlayback } from '@features/playback/core/errors';
import { msToSeconds, progressSecondsToMs } from '@features/playback/core/time';

const SEEK_STEP_SECONDS = 10;
const POSITION_STATE_THROTTLE_MS = 1000;

interface LatestPlayback {
  current: PlaybackContextValue;
}

interface LastSyncRef {
  current: number;
}

function artworkOf(track: PlaybackTrack): MediaImage[] {
  const { artworkUrl } = track;
  if (artworkUrl === null || artworkUrl === '') return Array.of<MediaImage>();
  return [{ src: artworkUrl, sizes: '512x512', type: '' }];
}

function trackMetadata(track: PlaybackTrack): MediaMetadata {
  const artwork = artworkOf(track);
  return new MediaMetadata({ title: track.title, artist: track.artist, artwork });
}

function browserPlaybackState(
  track: PlaybackTrack | null,
  status: PlaybackContextValue['status'],
): MediaSessionPlaybackState {
  if (!track) return 'none';
  return status === 'playing' ? 'playing' : 'paused';
}

function syncMetadataAndState(
  session: MediaSession,
  track: PlaybackTrack | null,
  status: PlaybackContextValue['status'],
): void {
  session.metadata = track ? trackMetadata(track) : null;
  session.playbackState = browserPlaybackState(track, status);
}

interface PositionSnapshot {
  positionMs: number;
  durationMs: number;
  rate: number;
}

function syncPositionState(session: MediaSession, snapshot: PositionSnapshot): void {
  const { positionMs, durationMs, rate } = snapshot;
  if (!('setPositionState' in session) || !Number.isFinite(durationMs) || durationMs <= 0) return;
  const position = msToSeconds(Math.min(positionMs, durationMs));
  try {
    session.setPositionState({ duration: msToSeconds(durationMs), position, playbackRate: rate });
  } catch (error) {
    warnPlayback('media session position update failed', {}, error);
  }
}

function seekOffsetMs(details: MediaSessionActionDetails): number {
  return progressSecondsToMs(details.seekOffset ?? SEEK_STEP_SECONDS);
}

function seekTo(playback: PlaybackContextValue, details: MediaSessionActionDetails): void {
  if (details.seekTime == null || !Number.isFinite(details.seekTime)) return;
  playback.seekTo(progressSecondsToMs(details.seekTime));
}

function seekBy(playback: PlaybackContextValue, deltaMs: number): void {
  const target = Math.max(0, playback.positionMs + deltaMs);
  const clamped = Number.isFinite(playback.durationMs)
    ? Math.min(target, playback.durationMs)
    : target;
  playback.seekTo(clamped);
}

type ActionEntry = [MediaSessionAction, MediaSessionActionHandler];

function transportEntries(latest: LatestPlayback): ActionEntry[] {
  return [
    ['play', () => latest.current.resume()],
    ['pause', () => latest.current.pause()],
    ['previoustrack', () => void latest.current.skipPrevious()],
    ['nexttrack', () => void latest.current.skipNext()],
  ];
}

function seekEntries(latest: LatestPlayback): ActionEntry[] {
  return [
    ['seekto', (details) => seekTo(latest.current, details)],
    ['seekbackward', (details) => seekBy(latest.current, -seekOffsetMs(details))],
    ['seekforward', (details) => seekBy(latest.current, seekOffsetMs(details))],
  ];
}

function actionEntries(latest: LatestPlayback): ActionEntry[] {
  return [...transportEntries(latest), ...seekEntries(latest)];
}

type ActionHandler = MediaSessionActionHandler | null;

function trySetHandler(session: MediaSession, action: MediaSessionAction, h: ActionHandler): void {
  try {
    session.setActionHandler(action, h);
  } catch (error) {
    warnPlayback('media session rejected an action handler', { action }, error);
  }
}

function clearActionHandlers(session: MediaSession, entries: readonly ActionEntry[]): void {
  for (const [action] of entries) trySetHandler(session, action, null);
}

function registerActionHandlers(
  session: MediaSession,
  entries: readonly ActionEntry[],
): () => void {
  for (const [action, onAction] of entries) trySetHandler(session, action, onAction);
  return () => clearActionHandlers(session, entries);
}

function defaultSession(): MediaSession | undefined {
  return typeof navigator === 'object' && 'mediaSession' in navigator
    ? navigator.mediaSession
    : undefined;
}

function useLatestPlayback(playback: PlaybackContextValue): LatestPlayback {
  const latest = useRef(playback);
  useEffect(() => {
    latest.current = playback;
  });
  return latest;
}

function isStopped(playback: PlaybackContextValue): boolean {
  return playback.status === 'idle' && playback.track === null;
}

function dropActionHandlers(session: MediaSession | undefined, latest: LatestPlayback): undefined {
  if (session) clearActionHandlers(session, actionEntries(latest));
  return undefined;
}

function takeActionHandlers(
  session: MediaSession | undefined,
  latest: LatestPlayback,
): (() => void) | undefined {
  if (!session) return undefined;
  return registerActionHandlers(session, actionEntries(latest));
}

function useMediaSessionActions(
  session: MediaSession | undefined,
  playback: PlaybackContextValue,
  latest: LatestPlayback,
): void {
  const stopped = isStopped(playback);
  useEffect(
    () => (stopped ? dropActionHandlers(session, latest) : takeActionHandlers(session, latest)),
    [session, stopped, latest],
  );
}

function useMediaSessionMetadata(
  session: MediaSession | undefined,
  playback: PlaybackContextValue,
): void {
  const { track, status } = playback;
  useEffect(() => {
    if (session) syncMetadataAndState(session, track, status);
  }, [session, track, status]);
}

function isDueForSync(lastSyncRef: LastSyncRef, now: number): boolean {
  if (now - lastSyncRef.current < POSITION_STATE_THROTTLE_MS) return false;
  lastSyncRef.current = now;
  return true;
}

type MaybeSession = MediaSession | undefined;

function useMediaSessionPosition(session: MaybeSession, playback: PlaybackContextValue): void {
  const rate = useStore(usePlayerStores().rate, (s) => s.rate);
  const { positionMs, durationMs } = playback;
  const lastSyncRef = useRef(0);
  useEffect(() => {
    if (session && isDueForSync(lastSyncRef, wallNow()))
      syncPositionState(session, { positionMs, durationMs, rate });
  }, [session, positionMs, durationMs, rate]);
}

export function useMediaSession(
  playback: PlaybackContextValue,
  session: MediaSession | undefined = defaultSession(),
): void {
  const latest = useLatestPlayback(playback);
  useMediaSessionActions(session, playback, latest);
  useMediaSessionMetadata(session, playback);
  useMediaSessionPosition(session, playback);
}
