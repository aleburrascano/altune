import type { Player, PlayerSnapshot } from '@features/playback/ports/player';
import { warn } from '@shared/log';

const MS_PER_SECOND = 1000;
const SEEK_STEP_MS = 10_000;
const ARTWORK_SIZES = '512x512';

export interface MediaSessionLike {
  metadata: MediaMetadata | null;
  playbackState: MediaSessionPlaybackState;
  setActionHandler(action: MediaSessionAction, onAction: MediaSessionActionHandler | null): void;
  setPositionState(state?: MediaPositionState): void;
}

export interface MediaMetadataFactory {
  create(init: MediaMetadataInit): MediaMetadata;
}

function stateOf(snapshot: PlayerSnapshot): MediaSessionPlaybackState {
  if (snapshot.current === null) return 'none';
  return snapshot.phase === 'playing' || snapshot.phase === 'loading' ? 'playing' : 'paused';
}

function metadataInit(snapshot: PlayerSnapshot): MediaMetadataInit | null {
  const { current } = snapshot;
  if (current === null) return null;
  const artwork = [current.artworkUrl]
    .filter((src) => src !== null)
    .map((src) => ({ src, sizes: ARTWORK_SIZES, type: '' }));
  return { title: current.title, artist: current.artist, artwork };
}

function tryHandler(
  session: MediaSessionLike,
  action: MediaSessionAction,
  onAction: MediaSessionActionHandler | null,
): void {
  try {
    session.setActionHandler(action, onAction);
  } catch (error) {
    warn('[playback] the media session rejected an action', error);
  }
}

function seekBy(player: Player, deltaMs: number): void {
  const { positionMs, durationMs } = player.getSnapshot();
  const target = Math.max(0, positionMs + deltaMs);
  player.seek(durationMs > 0 ? Math.min(target, durationMs) : target);
}

function bindActions(session: MediaSessionLike, player: Player): void {
  tryHandler(session, 'play', () => {
    player.resume('remote');
  });
  tryHandler(session, 'pause', () => {
    player.pause();
  });
  tryHandler(session, 'previoustrack', () => {
    player.skipPrevious('remote');
  });
  tryHandler(session, 'nexttrack', () => {
    player.skipNext('remote');
  });
  tryHandler(session, 'seekto', (details) => {
    if (details.seekTime !== undefined && Number.isFinite(details.seekTime)) {
      player.seek(details.seekTime * MS_PER_SECOND);
    }
  });
  tryHandler(session, 'seekbackward', (details) => {
    seekBy(player, -(details.seekOffset ?? SEEK_STEP_MS / MS_PER_SECOND) * MS_PER_SECOND);
  });
  tryHandler(session, 'seekforward', (details) => {
    seekBy(player, (details.seekOffset ?? SEEK_STEP_MS / MS_PER_SECOND) * MS_PER_SECOND);
  });
}

function positionKey(snapshot: PlayerSnapshot): string {
  const second = Math.floor(snapshot.positionMs / MS_PER_SECOND);
  return `${snapshot.current?.key ?? ''}|${String(snapshot.durationMs)}|${String(snapshot.rate)}|${String(second)}|${snapshot.phase}`;
}

function syncPosition(session: MediaSessionLike, snapshot: PlayerSnapshot): void {
  try {
    if (snapshot.current === null || snapshot.durationMs <= 0) {
      session.setPositionState();
      return;
    }
    session.setPositionState({
      duration: snapshot.durationMs / MS_PER_SECOND,
      position: Math.min(snapshot.positionMs, snapshot.durationMs) / MS_PER_SECOND,
      playbackRate: snapshot.rate,
    });
  } catch (error) {
    warn('[playback] the media session rejected a position', error);
  }
}

export function bindMediaSession(
  session: MediaSessionLike,
  metadata: MediaMetadataFactory,
  player: Player,
): () => void {
  bindActions(session, player);
  let shownKey: string | null = null;
  let shownPosition = '';
  function sync(): void {
    const snapshot = player.getSnapshot();
    const init = metadataInit(snapshot);
    const key = snapshot.current?.key ?? null;
    if (key !== shownKey) {
      shownKey = key;
      session.metadata = init === null ? null : metadata.create(init);
    }
    session.playbackState = stateOf(snapshot);
    const position = positionKey(snapshot);
    if (position === shownPosition) return;
    shownPosition = position;
    syncPosition(session, snapshot);
  }
  sync();
  return player.subscribe(sync);
}
