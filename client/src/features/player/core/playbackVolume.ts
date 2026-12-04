import { createStore, type StoreApi } from 'zustand/vanilla';

declare const volumeBrand: unique symbol;
export type Volume = number & { readonly [volumeBrand]: true };

export function toVolume(value: number): Volume {
  const clamped = Number.isNaN(value) ? 0 : Math.min(1, Math.max(0, value));
  return clamped as Volume;
}

interface PlaybackVolumeState {
  volume: Volume;
  setVolume: (volume: Volume) => void;
}

export type PlaybackVolumeStore = StoreApi<PlaybackVolumeState>;

export function createPlaybackVolumeStore(): PlaybackVolumeStore {
  return createStore<PlaybackVolumeState>((set) => ({
    volume: toVolume(1),
    setVolume: (volume) => set({ volume }),
  }));
}

export function bindAudioVolume(audio: HTMLAudioElement, store: PlaybackVolumeStore): () => void {
  audio.volume = store.getState().volume;
  return store.subscribe((state) => {
    audio.volume = state.volume;
  });
}
