import type { TrackId } from '@shared/catalog';
import {
  nextLifecycle,
  type LifecyclePhase,
} from '@features/acquisition/core/acquisitionLifecycle';
import {
  createFailureShownOnce,
  recordRetryRequest,
  recordRetryTapped,
  type RetryEntryPoint,
  type RetrySkipReason,
} from '@features/acquisition/core/acquisitionTelemetry';
import { createAudioReplaced, type AudioReplaced } from '@features/acquisition/core/audioReplaced';
import {
  createDownloadStore,
  type DownloadMeta,
  type DownloadStore,
} from '@features/acquisition/core/downloadStore';
import { stageToPhase, type AcquisitionPhase } from '@features/acquisition/core/stagePhase';
import {
  createTrackStatusStore,
  type OnSignOut,
  type TrackStatusStore,
} from '@features/acquisition/core/trackStatusStore';

const PROGRESS_PHASE: Partial<Record<AcquisitionPhase, LifecyclePhase>> = {
  finding: 'finding',
  downloading: 'downloading',
  finishing: 'finishing',
};

export interface AcquisitionTelemetry {
  failureShownOnce: (trackId: TrackId, message: string) => void;
  retryTapped: (trackId: TrackId, entryPoint: RetryEntryPoint | undefined) => void;
  retrySkipped: (
    trackId: TrackId,
    entryPoint: RetryEntryPoint | undefined,
    reason: RetrySkipReason,
  ) => void;
}

export interface Acquisition {
  trackStatus: TrackStatusStore;
  downloads: DownloadStore;
  audioReplaced: AudioReplaced;
  telemetry: AcquisitionTelemetry;
  isStaleStart: (trackId: TrackId) => boolean;
  downloadProgressed: (trackId: TrackId, stage: string | null, meta: DownloadMeta) => void;
}

export interface AcquisitionDeps {
  onSignOut: OnSignOut;
}

export function createAcquisition({ onSignOut }: AcquisitionDeps): Acquisition {
  const trackStatus = createTrackStatusStore(onSignOut);
  const downloads = createDownloadStore(onSignOut);
  return {
    trackStatus,
    downloads,
    audioReplaced: createAudioReplaced(),
    telemetry: {
      failureShownOnce: createFailureShownOnce(),
      retryTapped: recordRetryTapped,
      retrySkipped: (trackId, entryPoint, reason) =>
        recordRetryRequest(trackId, entryPoint, { kind: 'skipped', reason }),
    },
    isStaleStart: (trackId) => {
      const status = trackStatus.getState().statusOf(trackId)?.acquisitionStatus;
      const phase = downloads.getState().entries[trackId]?.phase;
      return nextLifecycle({ status, phase }, { type: 'started' }) === null;
    },
    downloadProgressed: (trackId, stage, meta) => {
      const phase = PROGRESS_PHASE[stageToPhase(stage)];
      if (phase) downloads.getState().progress(trackId, phase, meta);
    },
  };
}
