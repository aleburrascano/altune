import { create } from 'zustand';
import { isReady, type TrackId, type TrackStatus } from '@shared/catalog';
import { nextLifecycle } from '@features/acquisition/core/acquisitionLifecycle';
import type {
  AcquisitionTelemetryRecorder,
  StatusChangeSource,
} from '@features/acquisition/core/acquisitionTelemetry';

export type OnSignOut = (listener: () => void) => () => void;

interface TrackStatusState {
  statuses: Record<string, TrackStatus>;
  identities: Record<string, TrackId>;
  readyTrackIds: readonly TrackId[];
  patch: (trackId: TrackId, status: TrackStatus, source?: StatusChangeSource) => void;
  adopt: (trackId: TrackId, status: TrackStatus) => TrackStatus;
  remove: (trackId: TrackId) => void;
  link: (identity: string | null, trackId: TrackId) => void;
  statusOf: (trackId: TrackId | null) => TrackStatus | undefined;
  trackIdOf: (identity: string | null) => TrackId | undefined;
  reset: () => void;
}

type TrackStatusEntries = Pick<TrackStatusState, 'statuses' | 'identities' | 'readyTrackIds'>;

const READY_STATUS_LIMIT = 512;

function isReadyStatus(status: TrackStatus | undefined): boolean {
  return isReady(status?.acquisitionStatus);
}

function withoutKeys<T>(entries: Record<string, T>, drop: ReadonlySet<string>): Record<string, T> {
  return Object.fromEntries(Object.entries(entries).filter(([key]) => !drop.has(key)));
}

function withoutLinksTo(
  identities: Record<string, TrackId>,
  drop: ReadonlySet<string>,
): Record<string, TrackId> {
  return Object.fromEntries(Object.entries(identities).filter(([, linked]) => !drop.has(linked)));
}

function prunedToReadyLimit(entries: TrackStatusEntries): TrackStatusEntries {
  const overflow = entries.readyTrackIds.length - READY_STATUS_LIMIT;
  if (overflow <= 0) return entries;
  const evicted = new Set<string>(entries.readyTrackIds.slice(0, overflow));
  return {
    statuses: withoutKeys(entries.statuses, evicted),
    identities: withoutLinksTo(entries.identities, evicted),
    readyTrackIds: entries.readyTrackIds.slice(overflow),
  };
}

export function createTrackStatusStore(
  onSignOut: OnSignOut,
  recordStatusChanged: AcquisitionTelemetryRecorder['recordStatusChanged'],
) {
  const store = create<TrackStatusState>((set, get) => ({
    statuses: {},
    identities: {},
    readyTrackIds: [],
    patch: (trackId, status, source = 'response') => {
      const prior = get().statuses[trackId]?.acquisitionStatus ?? null;
      set((s) => {
        const statuses = { ...s.statuses, [trackId]: status };
        if (!isReadyStatus(status) || isReadyStatus(s.statuses[trackId])) return { statuses };
        return prunedToReadyLimit({
          statuses,
          identities: s.identities,
          readyTrackIds: [...s.readyTrackIds, trackId],
        });
      });
      if (prior !== status.acquisitionStatus)
        recordStatusChanged(trackId, prior, status.acquisitionStatus, source);
    },
    adopt: (trackId, status) => {
      const held = get().statuses[trackId];
      const state = { status: held?.acquisitionStatus, phase: undefined };
      const next = nextLifecycle(state, { type: 'response', status: status.acquisitionStatus });
      if (next === null && held !== undefined) return held;
      get().patch(trackId, status, 'response');
      return status;
    },
    remove: (trackId) =>
      set((s) => {
        if (!(trackId in s.statuses)) return s;
        return {
          statuses: withoutKeys(s.statuses, new Set<string>([trackId])),
          readyTrackIds: s.readyTrackIds.filter((id) => id !== trackId),
        };
      }),
    link: (identity, trackId) => {
      if (identity === null) return;
      set((s) => ({ identities: { ...s.identities, [identity]: trackId } }));
    },
    statusOf: (trackId) => (trackId === null ? undefined : get().statuses[trackId]),
    trackIdOf: (identity) => (identity === null ? undefined : get().identities[identity]),
    reset: () => set({ statuses: {}, identities: {}, readyTrackIds: [] }),
  }));
  onSignOut(() => store.getState().reset());
  return store;
}

export type TrackStatusStore = ReturnType<typeof createTrackStatusStore>;
