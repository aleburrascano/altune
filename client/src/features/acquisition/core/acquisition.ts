import type { TrackId } from '@shared/catalog';
import {
  nextLifecycle,
  type LifecyclePhase,
} from '@features/acquisition/core/acquisitionLifecycle';
import type { Telemetry } from '@shared/telemetry';
import {
  createAcquisitionTelemetry,
  type RetryEntryPoint,
  type RetryRequestOutcome,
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
  retryRequest: (
    trackId: TrackId,
    entryPoint: RetryEntryPoint | undefined,
    outcome: RetryRequestOutcome,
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
  telemetry: Pick<Telemetry, 'enqueueCritical'>;
}

export function createAcquisition({ onSignOut, telemetry }: AcquisitionDeps): Acquisition {
  const recorder = createAcquisitionTelemetry(telemetry);
  const trackStatus = createTrackStatusStore(onSignOut, recorder.recordStatusChanged);
  const downloads = createDownloadStore(onSignOut);
  return {
    trackStatus,
    downloads,
    audioReplaced: createAudioReplaced(),
    telemetry: {
      failureShownOnce: recorder.recordFailureShownOnce,
      retryTapped: recorder.recordRetryTapped,
      retrySkipped: (trackId, entryPoint, reason) =>
        recorder.recordRetryRequest(trackId, entryPoint, { kind: 'skipped', reason }),
      retryRequest: recorder.recordRetryRequest,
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
