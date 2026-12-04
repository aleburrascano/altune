import type { PlaybackErrorKind } from '@shared/catalog';
import { createHealthTally, type Telemetry } from '@shared/telemetry';

import { playStartSpeed } from '@features/playback/core/playStartSpeed';
import { warnPlayback } from '@features/playback/core/errors';

export type PrefetchFailureStage = 'resolve' | 'download' | 'swap';

export type QueueRestoreStage = 'fetch' | 'placeholder' | 'tracks' | 'rebuild' | 'native';

export type QueueRebuildRung = 'natural' | 'play_order' | 'exhausted';

const HEALTH_KEYS = [
  'prefetch_ok',
  'prefetch_failed_resolve',
  'prefetch_failed_download',
  'prefetch_failed_swap',
  'presign_ok',
  'presign_failed',
  'queue_rebuild_natural',
  'queue_rebuild_play_order',
  'queue_rebuild_exhausted',
  'playback_failed_network',
  'playback_failed_auth',
  'playback_failed_not_found',
  'playback_failed_decode',
  'playback_failed_queue_out_of_sync',
  'playback_failed_queue_update_failed',
  'playback_failed_unknown',
  'audio_recovery_failed',
  'play_attempt',
  'play_ok',
  'play_start_fast',
  'play_start_slow',
  'queue_save_failed',
  'queue_restore_failed_fetch',
  'queue_restore_failed_placeholder',
  'queue_restore_failed_tracks',
  'queue_restore_failed_rebuild',
  'queue_restore_failed_native',
  'queue_state_rejected',
] as const;

type HealthKey = (typeof HEALTH_KEYS)[number];

export function createPlaybackHealth(telemetry: Pick<Telemetry, 'recordEvent' | 'onBackground'>) {
  return createHealthTally<HealthKey>({
    telemetry,
    eventType: 'playback_health',
    keys: HEALTH_KEYS,
    onFlushFailure: (err: unknown) => {
      warnPlayback('failed to record playback health', {}, err);
    },
  });
}

export type PlaybackHealth = ReturnType<typeof createPlaybackHealth>;

export function recordPrefetchOutcome(
  health: PlaybackHealth,
  outcome: 'ok' | PrefetchFailureStage,
): void {
  health.count(outcome === 'ok' ? 'prefetch_ok' : `prefetch_failed_${outcome}`);
}

export function recordPresignOk(health: PlaybackHealth): void {
  health.count('presign_ok');
}

export function recordPresignFailed(health: PlaybackHealth): void {
  health.count('presign_failed');
}

export function recordQueueRebuildOutcome(health: PlaybackHealth, rung: QueueRebuildRung): void {
  health.count(`queue_rebuild_${rung}`);
}

export function recordPlaybackFailure(health: PlaybackHealth, kind: PlaybackErrorKind): void {
  health.count(`playback_failed_${kind}`);
}

export function recordPlayAttempt(health: PlaybackHealth): void {
  health.count('play_attempt');
}

export function recordPlayStarted(health: PlaybackHealth, startMs: number): void {
  health.count('play_ok');
  health.count(`play_start_${playStartSpeed(startMs)}`);
}

export function recordAudioRecoveryFailure(health: PlaybackHealth): void {
  health.count('audio_recovery_failed');
}

export function recordQueueSaveFailure(health: PlaybackHealth): void {
  health.count('queue_save_failed');
}

export function recordQueueRestoreFailure(health: PlaybackHealth, stage: QueueRestoreStage): void {
  health.count(`queue_restore_failed_${stage}`);
}

export function recordQueueStateRejected(health: PlaybackHealth): void {
  health.count('queue_state_rejected');
}
