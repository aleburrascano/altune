import TrackPlayer from 'react-native-track-player';

import type { AuthSource } from '@shared/auth';
import type { PlaybackTrack } from '@shared/catalog';
import type { SessionLifecycle } from '@shared/session';
import type { Telemetry } from '@shared/telemetry';
import { appLoadedAt } from '@shared/timing';

import { progressSecondsToMs } from '@features/playback/core/time';
import {
  createLoadTokens,
  type LoadToken,
  type LoadTokens,
} from '@features/playback/core/loadToken';
import type { PlayerStores } from '@features/playback/core/playerStores';
import { createPresignWindow, type PresignWindow } from '@features/playback/core/presignWindow';
import type { QueueStoreAccess } from '@features/playback/core/queueTypes';
import type { PlaybackPort } from '@features/playback/ports/ports';
import { createEnsurePlayerSetup } from '@features/playback/adapters/native/initPlayer';
import {
  createNativeQueueLock,
  type NativeQueueLock,
} from '@features/playback/adapters/native/nativeQueueLock';
import {
  createNativeSyncGuard,
  type NativeSyncGuard,
} from '@features/playback/adapters/native/nativeSyncGuard';
import {
  createPlayStartTiming,
  type PlayStartTiming,
} from '@features/playback/adapters/native/playStartTiming';
import {
  createRecoveryBudget,
  type RecoveryBudget,
} from '@features/playback/adapters/native/recoveryBudget';
import { createSwapMemory, type SwapMemory } from '@features/playback/adapters/native/swapMemory';

export interface RequestedTail {
  queue: QueueStoreAccess;
  upcoming: readonly PlaybackTrack[];
  token: LoadToken;
}

export interface TailRequests {
  requested: RequestedTail | null;
  inFlight: Promise<boolean> | null;
}

export interface ReconcileState {
  inFlight: boolean;
}

export interface PrefetchState {
  inflight: Map<string, AbortController>;
  invalidated: Set<string>;
  superseded: WeakSet<AbortController>;
}

export type PlayerTelemetry = Pick<Telemetry, 'recordEvent' | 'reportClientError'>;

export interface NativeSession {
  port: PlaybackPort;
  lifecycle: SessionLifecycle;
  telemetry: PlayerTelemetry;
  authSource: Pick<AuthSource, 'getSession' | 'isRenewing'>;
  stores: PlayerStores;
  artworkPlaceholderUri: () => string;
  ensureSetup: () => Promise<void>;
  loadTokens: LoadTokens;
  presignWindow: PresignWindow;
  queueLock: NativeQueueLock;
  swaps: SwapMemory;
  recoveryBudget: RecoveryBudget;
  syncGuard: NativeSyncGuard;
  playStart: PlayStartTiming;
  tails: TailRequests;
  reconcile: ReconcileState;
  prefetch: PrefetchState;
}

export interface NativeSessionDeps {
  port: PlaybackPort;
  lifecycle: SessionLifecycle;
  telemetry: PlayerTelemetry;
  authSource: Pick<AuthSource, 'getSession' | 'isRenewing'>;
  stores: PlayerStores;
  artworkPlaceholderUri: () => string;
}

async function playerPositionMs(): Promise<number> {
  const { position } = await TrackPlayer.getProgress();
  return progressSecondsToMs(position);
}

export function createNativeSession(deps: NativeSessionDeps): NativeSession {
  const playStart = createPlayStartTiming(deps.stores.health, deps.telemetry, {
    launchedAt: appLoadedAt(),
    isSessionRenewing: () => deps.authSource.isRenewing(),
    readPositionMs: playerPositionMs,
  });
  return {
    port: deps.port,
    lifecycle: deps.lifecycle,
    telemetry: deps.telemetry,
    authSource: deps.authSource,
    stores: deps.stores,
    artworkPlaceholderUri: deps.artworkPlaceholderUri,
    ensureSetup: createEnsurePlayerSetup(TrackPlayer, () => playStart.noteSetupNeeded()),
    loadTokens: createLoadTokens(),
    presignWindow: createPresignWindow(),
    queueLock: createNativeQueueLock(),
    swaps: createSwapMemory(),
    recoveryBudget: createRecoveryBudget(),
    syncGuard: createNativeSyncGuard(),
    playStart,
    tails: { requested: null, inFlight: null },
    reconcile: { inFlight: false },
    prefetch: { inflight: new Map(), invalidated: new Set(), superseded: new WeakSet() },
  };
}
