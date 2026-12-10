import { createStore, type StoreApi } from 'zustand/vanilla';

const RATE_THREE_QUARTERS = 0.75;
const RATE_NORMAL = 1;
const RATE_ONE_AND_QUARTER = 1.25;
const RATE_ONE_AND_HALF = 1.5;
const RATE_ONE_AND_THREE_QUARTERS = 1.75;
const RATE_DOUBLE = 2;

export const PLAYBACK_RATES = [
  RATE_THREE_QUARTERS,
  RATE_NORMAL,
  RATE_ONE_AND_QUARTER,
  RATE_ONE_AND_HALF,
  RATE_ONE_AND_THREE_QUARTERS,
  RATE_DOUBLE,
] as const;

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
