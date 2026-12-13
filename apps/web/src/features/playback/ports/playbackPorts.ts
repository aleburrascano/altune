import type { AudioUrl } from '@features/playback/core/audioUrls';
import type { Lyrics, LyricsRequest } from '@features/playback/core/lyrics';
import type { RepeatMode } from '@features/playback/core/queue';
import type { QueueTrack } from '@features/playback/core/track';
import type { BuiltEvent, Journey, JourneyEnv, PlayStartFields } from '@shared/telemetry';

export interface AudioUrlBatch {
  readonly urls: readonly AudioUrl[];
  readonly prefetchEnabled: boolean;
}

export interface AudioUrlsPort {
  resolve(trackIds: readonly string[], signal?: AbortSignal): Promise<AudioUrlBatch>;
}

export interface AudioRecoveryPort {
  recover(trackId: string): Promise<void>;
}

export type SavedSource =
  | { readonly kind: 'library' }
  | { readonly kind: 'playlist'; readonly playlistId: string; readonly name: string }
  | { readonly kind: 'search'; readonly query: string };

export interface SavedQueue {
  readonly trackIds: readonly string[];
  readonly naturalOrder: readonly string[];
  readonly currentIndex: number;
  readonly positionMs: number;
  readonly shuffled: boolean;
  readonly repeat: RepeatMode;
  readonly source: SavedSource | null;
  readonly currentTrack: QueueTrack | null;
  readonly currentUnavailable: boolean;
}

export interface QueueToSave {
  readonly trackIds: readonly string[];
  readonly naturalOrder: readonly string[];
  readonly currentIndex: number;
  readonly positionMs: number;
  readonly shuffled: boolean;
  readonly repeat: RepeatMode;
  readonly source: SavedSource | null;
}

export interface LibraryTracks {
  readonly tracks: readonly QueueTrack[];
  readonly truncated: boolean;
}

export interface QueueStatePort {
  load(signal?: AbortSignal): Promise<SavedQueue | null>;
  save(queue: QueueToSave): Promise<void>;
  libraryTracks(signal?: AbortSignal): Promise<LibraryTracks>;
}

export type PlayStartPayload = PlayStartFields;

export interface TelemetryPort {
  recordPlayStart(payload: PlayStartPayload): Promise<void>;
}

export interface CachedAudio {
  readonly url: string;
  release(): void;
}

export interface AudioStore {
  ready(): Promise<void>;
  has(trackId: string): boolean;
  open(trackId: string): Promise<CachedAudio | null>;
  fill(trackId: string, signal: AbortSignal): Promise<void>;
  clear(): Promise<void>;
}

export type EngineFailure = 'network' | 'decode' | 'unsupported' | 'unknown';

export type EngineEvent =
  | { readonly type: 'playing' }
  | { readonly type: 'waiting' }
  | { readonly type: 'paused' }
  | { readonly type: 'ended' }
  | { readonly type: 'ready' }
  | { readonly type: 'time'; readonly positionMs: number }
  | { readonly type: 'duration'; readonly durationMs: number }
  | { readonly type: 'failed'; readonly reason: EngineFailure };

export interface EngineSource {
  readonly url: string;
  readonly startMs: number;
  readonly autoplay: boolean;
}

export interface LyricsPort {
  get(request: LyricsRequest, signal?: AbortSignal): Promise<Lyrics>;
}

export interface Timers {
  after(delayMs: number, run: () => void): () => void;
}

export interface AudioEngine {
  setRate(rate: number): void;
  setVolume(volume: number): void;
  load(source: EngineSource): void;
  play(): Promise<void>;
  pause(): void;
  seek(positionMs: number): void;
  release(): void;
  positionMs(): number;
  hasSource(): boolean;
  listen(listener: (event: EngineEvent) => void): () => void;
}

export interface ConnectionWarmer {
  warm(url: string): void;
}

export interface PlayerClock {
  readonly now: () => number;
  readonly monotonicNow: () => number;
  readonly newSeed: () => number;
}

export interface PlayerProbes {
  readonly launchedAt: number;
  readonly isSessionRenewing: () => boolean;
  readonly isOnline: () => boolean;
}

export interface JourneyPort {
  readonly env: JourneyEnv;
  readonly record: (event: BuiltEvent) => void;
  readonly opened: () => Journey<'app_opened'> | null;
}
