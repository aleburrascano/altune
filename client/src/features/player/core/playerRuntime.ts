import type { PlayerStores } from '@features/player/core/playerStores';
import type { PlaybackPort, PlayerQueue } from '@features/player/ports/ports';

type ResolvePlaceholderUri = () => string;

function noPlaceholderInstalled(): string {
  return '';
}

let activePort: PlaybackPort | null = null;
let activeStores: PlayerStores | null = null;
let resolveUri: ResolvePlaceholderUri = noPlaceholderInstalled;

export function playbackPort(): PlaybackPort {
  if (activePort === null) throw new Error('no playback port installed');
  return activePort;
}

export function installPlaybackPort(port: PlaybackPort): () => void {
  const previous = activePort;
  activePort = port;
  return () => {
    activePort = previous;
  };
}

export function playerStores(): PlayerStores {
  if (activeStores === null) throw new Error('no player stores installed');
  return activeStores;
}

export function installPlayerStores(stores: PlayerStores): () => void {
  const previous = activeStores;
  activeStores = stores;
  return () => {
    activeStores = previous;
  };
}

let activeQueue: PlayerQueue | null = null;

export function playerQueue(): PlayerQueue {
  if (activeQueue === null) throw new Error('no player queue installed');
  return activeQueue;
}

export function installPlayerQueue(queue: PlayerQueue): () => void {
  const previous = activeQueue;
  activeQueue = queue;
  return () => {
    activeQueue = previous;
  };
}

export function installArtworkPlaceholder(resolve: ResolvePlaceholderUri): void {
  resolveUri = resolve;
}

export function artworkPlaceholderUri(): string {
  return resolveUri();
}
