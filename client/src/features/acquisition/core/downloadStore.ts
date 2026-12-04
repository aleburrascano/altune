import { create } from 'zustand';

import {
  nextLifecycle,
  phaseRank,
  type LifecyclePhase,
} from '@features/acquisition/core/acquisitionLifecycle';
import type { TrackId } from '@shared/catalog';
import type { OnSignOut } from '@features/acquisition/core/trackStatusStore';

export type DownloadPhase = LifecyclePhase;

export interface DownloadEntry {
  trackId: TrackId;
  phase: DownloadPhase;
  title: string | null;
  artist: string | null;
  artworkUrl: string | null;
}

export interface DownloadMeta {
  title?: string | null;
  artist?: string | null;
  artworkUrl?: string | null;
}

const FINISHING_DWELL_MS = 500;
const DONE_HOLD_MS = 1_200;
const FAILED_HOLD_MS = 4_000;

interface DownloadState {
  entries: Record<string, DownloadEntry>;
  remembered: Record<string, DownloadMeta>;
  rememberMeta: (trackId: TrackId, meta: DownloadMeta) => void;
  start: (trackId: TrackId, meta?: DownloadMeta) => void;
  progress: (trackId: TrackId, phase: DownloadPhase, meta?: DownloadMeta) => void;
  complete: (trackId: TrackId) => void;
  fail: (trackId: TrackId) => void;
  remove: (trackId: TrackId) => void;
  reset: () => void;
}

function createTimers() {
  const byTrack = new Map<TrackId, ReturnType<typeof setTimeout>[]>();
  return {
    clear(trackId: TrackId): void {
      const list = byTrack.get(trackId);
      if (!list) return;
      list.forEach(clearTimeout);
      byTrack.delete(trackId);
    },
    drop(trackId: TrackId): void {
      byTrack.delete(trackId);
    },
    schedule(trackId: TrackId, fn: () => void, delayMs: number): void {
      const t = setTimeout(fn, delayMs);
      const list = byTrack.get(trackId);
      if (list) list.push(t);
      else byTrack.set(trackId, [t]);
    },
    clearAll(): void {
      byTrack.forEach((list) => list.forEach(clearTimeout));
      byTrack.clear();
    },
  };
}

function pickField(
  sources: readonly (DownloadEntry | DownloadMeta | undefined)[],
  key: 'title' | 'artist' | 'artworkUrl',
): string | null {
  for (const source of sources) {
    const value = source?.[key];
    if (value != null) return value;
  }
  return null;
}

function mergeMeta(sources: readonly (DownloadEntry | DownloadMeta | undefined)[]): DownloadMeta {
  return {
    title: pickField(sources, 'title'),
    artist: pickField(sources, 'artist'),
    artworkUrl: pickField(sources, 'artworkUrl'),
  };
}

function makeEntry(
  trackId: TrackId,
  phase: DownloadPhase,
  prev: DownloadEntry | undefined,
  meta?: DownloadMeta,
  remembered?: DownloadMeta,
): DownloadEntry {
  const merged = mergeMeta([meta, prev, remembered]);
  return {
    trackId,
    phase,
    title: merged.title ?? null,
    artist: merged.artist ?? null,
    artworkUrl: merged.artworkUrl ?? null,
  };
}

function withoutKey<T>(map: Record<string, T>, key: string): Record<string, T> {
  if (!(key in map)) return map;
  const next = { ...map };
  delete next[key];
  return next;
}

function isStalePhase(cur: DownloadEntry | undefined, phase: DownloadPhase): boolean {
  const state = { status: undefined, phase: cur?.phase };
  return nextLifecycle(state, { type: 'progress', phase }) === null;
}

export function createDownloadStore(onSignOut: OnSignOut) {
  const timers = createTimers();
  const store = create<DownloadState>((set, get) => ({
    entries: {},
    remembered: {},

    rememberMeta: (trackId, meta) => {
      set((s) => ({ remembered: { ...s.remembered, [trackId]: meta } }));
    },

    start: (trackId, meta) => {
      timers.clear(trackId);
      set((s) => ({
        entries: {
          ...s.entries,
          [trackId]: makeEntry(trackId, 'finding', s.entries[trackId], meta, s.remembered[trackId]),
        },
        remembered: withoutKey(s.remembered, trackId),
      }));
    },

    progress: (trackId, phase, meta) => {
      if (isStalePhase(get().entries[trackId], phase)) return;
      set((s) => ({
        entries: {
          ...s.entries,
          [trackId]: makeEntry(trackId, phase, s.entries[trackId], meta, s.remembered[trackId]),
        },
        remembered: withoutKey(s.remembered, trackId),
      }));
    },

    complete: (trackId) => {
      timers.clear(trackId);
      set((s) => ({
        entries: {
          ...s.entries,
          [trackId]: makeEntry(
            trackId,
            'finishing',
            s.entries[trackId],
            undefined,
            s.remembered[trackId],
          ),
        },
        remembered: withoutKey(s.remembered, trackId),
      }));
      timers.schedule(
        trackId,
        () => set((s) => updatePhaseIfPresent(s, trackId, 'done')),
        FINISHING_DWELL_MS,
      );
      timers.schedule(trackId, () => get().remove(trackId), FINISHING_DWELL_MS + DONE_HOLD_MS);
    },

    fail: (trackId) => {
      timers.clear(trackId);
      set((s) => ({
        ...forceSetPhase(s, trackId, 'failed'),
        remembered: withoutKey(s.remembered, trackId),
      }));
      const removeOnceSettled = (): void => {
        timers.drop(trackId);
        if (Object.values(get().entries).some(isInFlight)) {
          timers.schedule(trackId, removeOnceSettled, FAILED_HOLD_MS);
        } else {
          get().remove(trackId);
        }
      };
      timers.schedule(trackId, removeOnceSettled, FAILED_HOLD_MS);
    },

    remove: (trackId) => {
      timers.clear(trackId);
      set((s) => {
        if (!(trackId in s.entries) && !(trackId in s.remembered)) return s;
        const next = { ...s.entries };
        delete next[trackId];
        return { entries: next, remembered: withoutKey(s.remembered, trackId) };
      });
    },

    reset: () => {
      timers.clearAll();
      set({ entries: {}, remembered: {} });
    },
  }));
  onSignOut(() => store.getState().reset());
  return store;
}

export type DownloadStore = ReturnType<typeof createDownloadStore>;

function updatePhaseIfPresent(
  s: DownloadState,
  trackId: TrackId,
  phase: DownloadPhase,
): Partial<DownloadState> {
  if (!s.entries[trackId]) return s;
  return withPhase(s, trackId, phase);
}

function forceSetPhase(
  s: DownloadState,
  trackId: TrackId,
  phase: DownloadPhase,
): Partial<DownloadState> {
  return withPhase(s, trackId, phase);
}

function withPhase(
  s: DownloadState,
  trackId: TrackId,
  phase: DownloadPhase,
): Partial<DownloadState> {
  return {
    entries: {
      ...s.entries,
      [trackId]: makeEntry(trackId, phase, s.entries[trackId], undefined, s.remembered[trackId]),
    },
  };
}

export function isInFlight(entry: DownloadEntry): boolean {
  return entry.phase !== 'done' && entry.phase !== 'failed';
}

export function aggregatePhase(items: readonly DownloadEntry[]): DownloadPhase | undefined {
  if (items.length === 0) return undefined;
  const active = items.filter((e) => e.phase !== 'done');
  if (active.length === 0) return 'done';
  return active.reduce<DownloadPhase>(
    (min, e) => (phaseRank(e.phase) < phaseRank(min) ? e.phase : min),
    active[0]!.phase,
  );
}
