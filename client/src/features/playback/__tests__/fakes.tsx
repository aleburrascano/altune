import { useState, type PropsWithChildren, type ReactElement } from 'react';

import { HEALTH_BATCH } from '@shared/telemetry';
import { ApiError } from '@shared/failure';
import type { TrackId, TrackResponse } from '@shared/catalog';
import { testPlayerQueue, testQueue } from '@testing/fakes/playback/testQueue';
import { TestQueueProvider } from '@testing/fakes/playback/TestQueueProvider';
import { testAppAuth, testLifecycle, testTelemetry, TestServices } from '@testing/testServices';

import { toLibraryTrack } from '@features/playback/adapters/http/mapping';
import type { Lyrics, ResolvedAudio } from '@features/playback/core/media';
import { createPlayerStores, type PlayerStores } from '@features/playback/core/playerStores';
import type { SavedQueue } from '@features/playback/core/savedQueue';
import {
  createNativeSession,
  type NativeSession,
} from '@features/playback/adapters/native/nativeSession';
import { createTrackPlayerPlayback } from '@features/playback/adapters/native/trackPlayerPlayback';
import type {
  AudioReplacements,
  NativePlayback,
  PlaybackPort,
  PlayerNavigation,
} from '@features/playback/ports/ports';
import { PlayerProvider } from '@features/playback/view/PlayerProvider';
import { createPlaybackService } from '@features/playback/adapters/native/playbackService';
import { altuneWidgetBridge } from '@features/playback/adapters/native/altuneWidgetBridge';

let current: PlayerStores | null = null;

beforeEach(() => {
  current?.health.reset();
  current = createPlayerStores(testTelemetry);
});

export function testStores(): PlayerStores {
  if (current === null) throw new Error('testStores is only available inside a test');
  return current;
}

export const PLAYBACK_HEALTH_BATCH = HEALTH_BATCH;

export function flushPlaybackHealth(): void {
  testStores().health.flush();
}

export function resetPlaybackHealth(): void {
  testStores().health.reset();
}

const silentNavigation: PlayerNavigation = {
  openPlayer: () => undefined,
  openLyrics: () => undefined,
  openQueue: () => undefined,
  close: () => undefined,
};

const TEST_ARTWORK_PLACEHOLDER = 'file:///artwork-placeholder.png';

export function createTestSession(
  port: PlaybackPort = createMemoryPlaybackPort(),
  stores: PlayerStores = testStores(),
): NativeSession {
  return createNativeSession({
    port,
    lifecycle: testLifecycle,
    telemetry: testTelemetry,
    authSource: testAppAuth.source,
    stores,
    artworkPlaceholderUri: () => TEST_ARTWORK_PLACEHOLDER,
  });
}

export function playerContext(
  native?: NativePlayback,
  navigation: PlayerNavigation = silentNavigation,
  port: PlaybackPort = createMemoryPlaybackPort(),
): (props: PropsWithChildren) => ReactElement {
  return function PlayerContextWrapper({ children }: PropsWithChildren): ReactElement {
    const [playback] = useState(
      () => native ?? createTrackPlayerPlayback(createTestSession(port), testQueue),
    );
    return (
      <TestServices>
        <TestQueueProvider>
          <PlayerProvider
            port={port}
            native={playback}
            navigation={navigation}
            stores={testStores()}
            queue={testPlayerQueue}
          >
            {children}
          </PlayerProvider>
        </TestQueueProvider>
      </TestServices>
    );
  };
}

export const withNativePlayback = playerContext();

export interface RecordingAudioReplacements extends AudioReplacements {
  replaced: (trackId: TrackId) => void;
}

export function createAudioReplacements(): RecordingAudioReplacements {
  const listeners = new Set<(trackId: TrackId) => void>();
  return {
    subscribe: (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    replaced: (trackId) => listeners.forEach((listener) => listener(trackId)),
  };
}

export const audioReplacements = createAudioReplacements();

export function createTestPlaybackService(session: NativeSession): () => Promise<void> {
  return createPlaybackService({
    session,
    widget: altuneWidgetBridge,
    audioReplaced: audioReplacements,
    queue: testQueue,
  });
}

const MAX_ALL_TRACKS = 10_000;
const NOT_FOUND_STATUS = 404;
const MEMORY_API_BASE = 'https://memory.test';

export interface MemoryPlaybackSeed {
  audioUrls?: Record<string, { url: string; version: string }>;
  tracks?: TrackResponse[];
  lyrics?: Record<string, Lyrics>;
  queueState?: SavedQueue;
}

function notFound(what: string): ApiError {
  return new ApiError(NOT_FOUND_STATUS, `${what} not found`);
}

function emptyRecord<T>(): Record<string, T> {
  return Object.fromEntries(new Map<string, T>());
}

export function createMemoryPlaybackPort(seed: MemoryPlaybackSeed = {}): PlaybackPort {
  const audioUrls = seed.audioUrls ?? emptyRecord<{ url: string; version: string }>();
  const tracks = [...(seed.tracks ?? Array.of<TrackResponse>())];
  const lyrics = seed.lyrics ?? emptyRecord<Lyrics>();
  let queueState = seed.queueState;

  return {
    audioStreamUrl: (trackId) => `${MEMORY_API_BASE}/v1/tracks/${trackId}/audio`,
    pinnedUri: () => undefined,
    audioRequestHeaders: async () => ({}),
    recoverAudio: async (trackId) => {
      await Promise.resolve();
      if (audioUrls[trackId] === undefined) throw notFound(`track ${trackId}`);
    },
    fetchAudioUrls: async (trackIds) => {
      if (trackIds.length === 0) return [];
      await Promise.resolve();
      return trackIds.flatMap((trackId): ResolvedAudio[] => {
        const found = audioUrls[trackId];
        return found === undefined ? Array.of<ResolvedAudio>() : [{ trackId, ...found }];
      });
    },
    getQueueState: async () => {
      await Promise.resolve();
      if (queueState === undefined) throw notFound('queue state');
      return { ok: true, value: queueState };
    },
    saveQueueState: async (body) => {
      await Promise.resolve();
      queueState = body;
    },
    getLyrics: async ({ title }) => {
      await Promise.resolve();
      const found = lyrics[title];
      if (found === undefined) throw notFound(`lyrics for ${title}`);
      return found;
    },
    getAllTracks: async () => {
      await Promise.resolve();
      return {
        items: tracks.slice(0, MAX_ALL_TRACKS).map(toLibraryTrack),
        truncated: tracks.length > MAX_ALL_TRACKS,
      };
    },
  };
}
