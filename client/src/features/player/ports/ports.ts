import type { ContractError, Result } from '@shared/failure';
import type { PlaybackState, PlaybackTrack, TrackId } from '@shared/catalog';

import type { PlayerPhase } from '@features/player/core/derivePlaybackState';
import type { Lyrics, LyricsQuery, ResolvedAudio } from '@features/player/core/media';
import type {
  PlayerQueueStore,
  QueueStoreAccess,
  RepeatMode,
} from '@features/player/core/queueTypes';
import type { LibraryTrack, QueueToSave, SavedQueue } from '@features/player/core/savedQueue';

export interface AllTracks {
  items: LibraryTrack[];
  truncated: boolean;
}

export interface AudioReplacements {
  subscribe(listener: (trackId: TrackId) => void): () => void;
}

export interface PinnedAudio {
  pinnedUri(trackId: TrackId, expectedVersion?: string): string | undefined;
}

export interface PlaybackPort extends PinnedAudio {
  audioStreamUrl(trackId: TrackId): string;
  audioRequestHeaders(): Promise<Record<string, string>>;
  recoverAudio(trackId: TrackId): Promise<void>;
  fetchAudioUrls(trackIds: readonly TrackId[]): Promise<ResolvedAudio[]>;
  getQueueState(): Promise<Result<SavedQueue, ContractError>>;
  saveQueueState(queue: QueueToSave): Promise<void>;
  getLyrics(query: LyricsQuery, signal?: AbortSignal): Promise<Lyrics>;
  getAllTracks(): Promise<AllTracks>;
}

export interface PlaybackControls {
  startQueue(
    orderedTracks: readonly PlaybackTrack[],
    startIndex: number,
    options?: { autoplay?: boolean; startPositionMs?: number },
  ): Promise<void>;
  skipToQueueIndex(index: number): Promise<void>;
  reorderUpcoming(upcomingTracks: readonly PlaybackTrack[]): Promise<void>;
  appendToQueue(track: PlaybackTrack): Promise<void>;
  insertNext(track: PlaybackTrack, position: number): Promise<void>;
  skipNext(): Promise<void>;
  skipPrevious(): Promise<void>;
  removeQueueIndex(index: number): Promise<void>;
  play(track: PlaybackTrack): Promise<void>;
  pause(): void;
  resume(): void;
  seekTo(positionMs: number): void;
  setRate(rate: number): void;
  stop(): void;
  retry(): void;
}

export type PlaybackContextValue = PlaybackState & PlaybackControls;

export interface PlayerQueueControls {
  skipToIndex: (index: number) => void;
  removeFromQueue: (index: number) => void;
  moveQueueItem: (fromIndex: number, toIndex: number) => void;
  clearUpcoming: () => void;
  skipToNext: () => void;
  skipToPrevious: () => void;
  toggleShuffle: () => void;
  cycleRepeatMode: () => void;
}

export interface PlayerQueue {
  store: QueueStoreAccess;
  useQueuePlayback(transport: PlaybackControls): PlayerQueueControls;
}

export interface NativePlaybackActions {
  controls: PlaybackControls;
  syncIsPlaying: (isPlaying: boolean) => void;
  rememberTrack: (track: PlaybackTrack) => void;
}

export interface PlaybackProgress {
  readonly position: number;
  readonly duration: number;
}

export interface TrackChanged {
  readonly kind: 'trackChanged';
  readonly lastIndex: number | undefined;
  readonly lastPositionSeconds: number | undefined;
  readonly lastTrackDurationSeconds: number | undefined;
}

export interface QueueEnded {
  readonly kind: 'queueEnded';
  readonly index: number;
  readonly positionSeconds: number | undefined;
}

export type PlaybackTransition = TrackChanged | QueueEnded;

export type SetDisplayedTrack = (track: PlaybackTrack | null) => void;

export type MarkPlaceholder = (generation: number) => void;

export type IsSkippable = (state: PlayerQueueStore) => boolean;

export interface NativePlayback {
  useProgress(updateIntervalMs: number): PlaybackProgress;
  usePhase(): PlayerPhase;
  useTransitions(onTransition: (transition: PlaybackTransition) => void): void;
  ensureSetup(): Promise<void>;
  applyRepeatMode(mode: RepeatMode): Promise<void>;
  createActions(setTrack: SetDisplayedTrack, initialIsPlaying: boolean): NativePlaybackActions;
  restoreSavedQueue(markPlaceholder: MarkPlaceholder): Promise<void>;
  createQueueSaver(isSkippable: IsSkippable): () => Promise<void>;
}

export interface WidgetBridge {
  writeSnapshot(json: string): void;
  writeCoverFromUrl(url: string, fileName: string): Promise<void>;
  reloadWidget(): void;
}

export interface PlayerNavigation {
  openPlayer: () => void;
  openLyrics: () => void;
  openQueue: () => void;
  close: () => void;
}
