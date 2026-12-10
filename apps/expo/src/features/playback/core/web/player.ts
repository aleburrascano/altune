import type { TrackKey, PlaybackTrack } from '@shared/catalog';

import type { PlayerPhase } from '@features/playback/core/derivePlaybackState';
import type { RedactedPlaybackFailure } from '@features/playback/core/errors';
import type { PlaybackHealth } from '@features/playback/core/playbackHealth';
import type { PlayStartTracker, PlayTrigger } from '@features/playback/core/playStartTrace';
import type { QueueStoreAccess } from '@features/playback/core/queueTypes';
import type { PlaybackPort } from '@features/playback/ports/ports';

export interface WebPlayback {
  readonly track: PlaybackTrack | null;
  readonly phase: PlayerPhase;
  readonly failure: RedactedPlaybackFailure | null;
  readonly positionMs: number;
  readonly durationMs: number;
}

export interface PendingPresign {
  readonly key: TrackKey;
  readonly url: string;
  readonly issuedAt: number;
}

export interface WebAudioPlayer {
  readonly audio: HTMLAudioElement;
  readonly update: (patch: Partial<WebPlayback>) => void;
  readonly now: () => number;
  readonly queue: QueueStoreAccess;
  readonly port: PlaybackPort;
  readonly health: PlaybackHealth;
  readonly playStart: PlayStartTracker;
  loadSeq: number;
  awaitingSource: boolean;
  lastTrack: PlaybackTrack | null;
  sourceIssuedAt: number | null;
  recoveryAttempted: boolean;
  nextPresign: PendingPresign | null;
}

export interface LoadOptions {
  autoplay?: boolean;
  startPositionMs?: number;
  trigger?: PlayTrigger;
}

export type SourceOutcome =
  | { readonly url: string }
  | { readonly failure: RedactedPlaybackFailure };

export const IDLE_PLAYBACK: WebPlayback = {
  track: null,
  phase: 'paused',
  failure: null,
  positionMs: 0,
  durationMs: 0,
};

const HAVE_FUTURE_DATA = 3;

const SECONDS_PER_MINUTE = 60;
const MINUTES_PER_HOUR = 60;
const MS_PER_SECOND = 1000;

const PRESIGN_TTL_MS = MINUTES_PER_HOUR * SECONDS_PER_MINUTE * MS_PER_SECOND;
const PRESIGN_REFRESH_MARGIN_MS = SECONDS_PER_MINUTE * MS_PER_SECOND;

type PlayerState = Omit<
  WebAudioPlayer,
  'audio' | 'update' | 'now' | 'queue' | 'port' | 'health' | 'playStart'
>;

function initialPlayerState(): PlayerState {
  return {
    loadSeq: 0,
    awaitingSource: false,
    lastTrack: null,
    sourceIssuedAt: null,
    recoveryAttempted: false,
    nextPresign: null,
  };
}

export function createWebAudioPlayer(
  audio: HTMLAudioElement,
  setPlayback: (change: (prev: WebPlayback) => WebPlayback) => void,
  now: () => number,
  queue: QueueStoreAccess,
  port: PlaybackPort,
  health: PlaybackHealth,
  playStart: PlayStartTracker,
): WebAudioPlayer {
  function update(patch: Partial<WebPlayback>): void {
    setPlayback((prev) => ({ ...prev, ...patch }));
  }
  return { audio, update, now, queue, port, health, playStart, ...initialPlayerState() };
}

function phaseFromAudioElement(player: WebAudioPlayer): PlayerPhase {
  const { audio } = player;
  if (player.awaitingSource) return 'loading';
  if (audio.ended) return 'ended';
  if (audio.paused) return 'paused';
  return audio.readyState < HAVE_FUTURE_DATA ? 'loading' : 'playing';
}

export function syncPhase(player: WebAudioPlayer): void {
  player.update({ phase: phaseFromAudioElement(player) });
}

export function isPresignStale(issuedAt: number, now: number): boolean {
  return now - issuedAt >= PRESIGN_TTL_MS - PRESIGN_REFRESH_MARGIN_MS;
}

export function isSourceStale(player: WebAudioPlayer): boolean {
  if (player.sourceIssuedAt === null) return false;
  return isPresignStale(player.sourceIssuedAt, player.now());
}
