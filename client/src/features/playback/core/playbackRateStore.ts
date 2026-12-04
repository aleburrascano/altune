import { createStore, type StoreApi } from 'zustand/vanilla';

export const PLAYBACK_RATES = [0.75, 1, 1.25, 1.5, 1.75, 2] as const;

interface PlaybackRateState {
  rate: number;
  setRate: (rate: number) => void;
}

export type PlaybackRateStore = StoreApi<PlaybackRateState>;

export function createPlaybackRateStore(): PlaybackRateStore {
  return createStore<PlaybackRateState>((set) => ({
    rate: 1,
    setRate: (rate) => set({ rate }),
  }));
}
