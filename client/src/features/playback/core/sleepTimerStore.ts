import { createStore, type StoreApi } from 'zustand/vanilla';

import { monotonicNow, wallNow } from '@shared/timing';

interface SleepTimerState {
  endsAt: number | null;
  monoDeadline: number | null;
  minutes: number | null;
  start: (minutes: number, now?: number, mono?: number) => void;
  cancel: () => void;
}

export type SleepTimerStore = StoreApi<SleepTimerState>;

export function createSleepTimerStore(): SleepTimerStore {
  return createStore<SleepTimerState>((set) => ({
    endsAt: null,
    monoDeadline: null,
    minutes: null,
    start: (minutes, now = wallNow(), mono = monotonicNow()) =>
      set({ endsAt: now + minutes * 60_000, monoDeadline: mono + minutes * 60_000, minutes }),
    cancel: () => set({ endsAt: null, monoDeadline: null, minutes: null }),
  }));
}
