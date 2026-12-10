import { testAcquisition } from '@testing/fakes/download/testAcquisition';
import { act, renderHook, waitFor } from '@testing-library/react-native';
import type { QueryClient } from '@tanstack/react-query';
import { pushedHref } from '@testing/typedDoubles';
import { discoveryResultFactory, trackResponseFactory } from '@testing/factories';
import {
  type DiscoveryResult,
  type CreateTrackRequest,
  type TrackResponse,
  asTrackId,
} from '@shared/catalog';
import { libraryKeys } from '@shared/query';
import { readDetailHandoff } from '@testing/test/services';

import { DetailNavigatorProvider } from '@features/search/view/detail/NavigatorProvider';
import type { DetailPort } from '@features/search/ports/detailPorts';
import { useAlbumDetailState } from '@features/search/view/album/useDetailState';
import { SAVE_ALL_CONCURRENCY } from '@features/search/core/saveTrack';
import {
  createMemoryDetailPort,
  type MemoryDetailSeed,
} from '@testing/fakes/search/inMemory/detailPort';
import { createPortWrapper, createTestQueryClient } from '@testing/queryHarness';

import {
  recordingNavigator,
  type RecordingNavigator,
} from '@features/search/__tests__/recordingNavigator';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import { flushPromises } from '@testing/flushPromises';

beforeEach(() => {
  recordLogs();
});

let navigator: RecordingNavigator;

beforeEach(() => {
  navigator = recordingNavigator();
});

const albumResult: DiscoveryResult = discoveryResultFactory.build({
  kind: 'album',
  title: 'Album',
  subtitle: 'Artist',
  image_url: null,
  confidence: 'high',
  sources: [{ provider: 'deezer', external_id: 'alb1', url: 'https://deezer/alb1' }],
  extras: {},
});

function unownedTrack(i: number, extras: Record<string, unknown> = {}): DiscoveryResult {
  return discoveryResultFactory.build({
    kind: 'track',
    title: `Track ${i}`,
    subtitle: 'Artist',
    image_url: null,
    confidence: 'high',
    sources: [],
    extras,
  });
}

function libraryTrack(i: number): TrackResponse {
  return trackResponseFactory.build({
    id: asTrackId(`lib-${i}`),
    title: `Elsewhere ${i}`,
    artist: 'Someone',
    album: 'Another Album',
    duration_seconds: null,
    added_at: '2024-01-01T00:00:00Z',
    acquisition_status: 'ready',
  });
}

const LOOKUP_LIMIT = 200;
const LAST_TRACK_INDEX = 2;
const QUEUED_BEYOND_LIMIT = 2;
const LOOKUP_MAX_PAGES = 5;
const LARGE_ALBUM_SIZE = 20;
const MAX_ROUNDS = 50;

interface Deferred {
  resolve: () => void;
  reject: (e: unknown) => void;
}

function savingPort(seed: MemoryDetailSeed) {
  const memory = createMemoryDetailPort(seed);
  let active = 0;
  let maxConcurrent = 0;
  const bodies: CreateTrackRequest[] = [];
  const pending: Deferred[] = [];
  const port: DetailPort = {
    ...memory,
    createTrack: (body) => {
      bodies.push(body);
      active += 1;
      maxConcurrent = Math.max(maxConcurrent, active);
      return new Promise<TrackResponse>((resolve, reject) => {
        pending.push({
          resolve: () => {
            active -= 1;
            resolve(memory.createTrack(body));
          },
          reject: (e) => {
            active -= 1;
            reject(e);
          },
        });
      });
    },
  };
  return {
    port,
    pending,
    get started() {
      return bodies.length;
    },
    get maxConcurrent() {
      return maxConcurrent;
    },
    savedTitles: () => bodies.map((b) => b.title),
    bodies,
  };
}

function albumSeed(tracks: DiscoveryResult[], seed: MemoryDetailSeed = {}): MemoryDetailSeed {
  return {
    ...seed,
    albumTracks: { Album: { items: tracks, provider_name: 'memory', status: 'ok' } },
  };
}

async function tick(): Promise<void> {
  await act(async () => {
    await flushPromises();
  });
}

const ALBUM_LOOKUP_KEY = libraryKeys.lookup('album_key:album|artist');

async function lookupSettled(client: QueryClient): Promise<void> {
  await waitFor(() =>
    expect(['success', 'error']).toContain(client.getQueryState(ALBUM_LOOKUP_KEY)?.status),
  );
}

async function renderAlbum(port: DetailPort, album: DiscoveryResult = albumResult, count = 0) {
  const client = createTestQueryClient({ mutations: true });
  const Ports = createPortWrapper(client, { detail: port });
  const hook = renderHook(() => useAlbumDetailState(album, '/discover/detail'), {
    wrapper: ({ children }) => (
      <Ports>
        <DetailNavigatorProvider navigator={navigator}>{children}</DetailNavigatorProvider>
      </Ports>
    ),
  });
  await waitFor(() => expect(hook.result.current.tracks).toHaveLength(count));
  await lookupSettled(client);
  return { ...hook, client };
}

beforeEach(() => {
  testAcquisition.trackStatus.getState().reset();
});

afterEach(() => {
  testAcquisition.trackStatus.getState().reset();
});

describe('useAlbumDetailState — onSaveAll', () => {
  it('bounds concurrent save requests instead of firing one per unowned track at once', async () => {
    const tracks = Array.from({ length: LARGE_ALBUM_SIZE }, (_, i) => unownedTrack(i));
    const dbl = savingPort(albumSeed(tracks));
    const { result } = await renderAlbum(dbl.port, albumResult, tracks.length);

    act(() => result.current.onSaveAll());
    for (let guard = 0; guard < MAX_ROUNDS; guard += 1) {
      await tick();
      if (dbl.started === tracks.length && dbl.pending.length === 0) break;
      await act(async () => dbl.pending.splice(0).forEach((d) => d.resolve()));
    }

    expect(dbl.started).toBe(tracks.length);
    expect(dbl.maxConcurrent).toBe(SAVE_ALL_CONCURRENCY);
    await waitFor(() => expect(result.current.savingAll).toBe(false));
    expect(result.current.lastBatch).toEqual({ saved: tracks.length, failed: 0 });
  });

  it('recovers the control after a partial failure rather than wedging on Saving… forever', async () => {
    const tracks = [unownedTrack(0), unownedTrack(1), unownedTrack(LAST_TRACK_INDEX)];
    const dbl = savingPort(albumSeed(tracks));
    const { result } = await renderAlbum(dbl.port, albumResult, tracks.length);

    act(() => result.current.onSaveAll());
    await waitFor(() => expect(dbl.pending).toHaveLength(tracks.length));

    expect(result.current.savingAll).toBe(true);

    await act(async () => {
      dbl.pending[1]!.reject(new Error('save failed'));
      dbl.pending[0]!.resolve();
      dbl.pending[2]!.resolve();
    });

    await waitFor(() => expect(result.current.savingAll).toBe(false));
    expect(result.current.lastBatch).toEqual({ saved: 2, failed: 1 });
    expect(result.current.owned.unownedCount).toBe(tracks.length);
  });

  it('saves a track tagged with an empty album under the containing album instead', async () => {
    const dbl = savingPort(albumSeed([unownedTrack(0, { album: '', album_artist: '' })]));
    const { result } = await renderAlbum(dbl.port, albumResult, 1);

    act(() => result.current.onSaveAll());
    await waitFor(() => expect(dbl.pending).toHaveLength(1));
    await act(async () => dbl.pending.splice(0).forEach((d) => d.resolve()));

    expect(dbl.bodies).toEqual([
      expect.objectContaining({ title: 'Track 0', album: 'Album', album_artist: 'Artist' }),
    ]);
    await waitFor(() => expect(result.current.savingAll).toBe(false));
  });

  it('retries only the tracks that failed when the control is tapped again', async () => {
    const tracks = [unownedTrack(0), unownedTrack(1), unownedTrack(LAST_TRACK_INDEX)];
    const dbl = savingPort(albumSeed(tracks));
    const { result } = await renderAlbum(dbl.port, albumResult, tracks.length);

    act(() => result.current.onSaveAll());
    await waitFor(() => expect(dbl.pending).toHaveLength(tracks.length));
    await act(async () => {
      dbl.pending[0]!.resolve();
      dbl.pending[1]!.reject(new Error('save failed'));
      dbl.pending[2]!.resolve();
    });
    await waitFor(() => expect(result.current.savingAll).toBe(false));

    act(() => result.current.onSaveAll());
    await waitFor(() => expect(dbl.started).toBe(tracks.length + 1));
    await tick();

    expect(dbl.savedTitles().slice(tracks.length)).toEqual(['Track 1']);
    await act(async () => dbl.pending.splice(tracks.length).forEach((d) => d.resolve()));
  });

  it('holds a track queued behind the concurrency limit out of its own row control', async () => {
    const tracks = Array.from({ length: SAVE_ALL_CONCURRENCY + QUEUED_BEYOND_LIMIT }, (_, i) =>
      unownedTrack(i),
    );
    const dbl = savingPort(albumSeed(tracks));
    const { result } = await renderAlbum(dbl.port, albumResult, tracks.length);

    act(() => result.current.onSaveAll());
    await waitFor(() => expect(dbl.started).toBe(SAVE_ALL_CONCURRENCY));
    await tick();

    expect(dbl.started).toBe(SAVE_ALL_CONCURRENCY);
    expect(result.current.isSavingInBatch(tracks[tracks.length - 1]!)).toBe(true);

    for (let guard = 0; guard < MAX_ROUNDS && dbl.started < tracks.length; guard += 1) {
      await act(async () => dbl.pending.splice(0).forEach((d) => d.resolve()));
      await tick();
    }
    await act(async () => dbl.pending.splice(0).forEach((d) => d.resolve()));

    await waitFor(() =>
      expect(result.current.isSavingInBatch(tracks[tracks.length - 1]!)).toBe(false),
    );
    expect(dbl.started).toBe(tracks.length);
  });

  it('ignores taps while a save-all run is already in flight', async () => {
    const tracks = [unownedTrack(0), unownedTrack(1)];
    const dbl = savingPort(albumSeed(tracks));
    const { result } = await renderAlbum(dbl.port, albumResult, tracks.length);

    act(() => result.current.onSaveAll());
    await tick();
    act(() => result.current.onSaveAll());
    await tick();

    expect(dbl.savedTitles()).toEqual(['Track 0', 'Track 1']);

    await act(async () => dbl.pending.splice(0).forEach((d) => d.resolve()));
    await waitFor(() => expect(result.current.savingAll).toBe(false));
  });
});

describe('saving all with a partial library lookup', () => {
  const oneTrack: DiscoveryResult = discoveryResultFactory.build({
    kind: 'track',
    title: 'A',
    subtitle: 'Artist',
    image_url: null,
    confidence: 'high',
    sources: [],
    extras: {},
  });

  describe('onSaveAll with a partial library lookup', () => {
    it('does not re-save when ownership is unknown', async () => {
      const library = Array.from({ length: LOOKUP_LIMIT * LOOKUP_MAX_PAGES + 1 }, (_, i) =>
        libraryTrack(i),
      );
      const dbl = savingPort(albumSeed([oneTrack], { tracks: library }));
      const { result } = await renderAlbum(dbl.port, albumResult, 1);

      act(() => result.current.onSaveAll());
      await tick();

      expect(dbl.started).toBe(0);
      expect(result.current.savingAll).toBe(false);
    });

    it('does not start a batch when the library lookup failed', async () => {
      const dbl = savingPort(albumSeed([oneTrack]));
      const port: DetailPort = {
        ...dbl.port,
        getTracks: () => Promise.reject(new Error('library down')),
      };
      const { result, client } = await renderAlbum(port, albumResult, 1);

      expect(client.getQueryState(ALBUM_LOOKUP_KEY)?.status).toBe('error');
      act(() => result.current.onSaveAll());
      await tick();

      expect(dbl.started).toBe(0);
      expect(result.current.savingAll).toBe(false);
    });

    it('saves the unowned tracks once the lookup is complete', async () => {
      const dbl = savingPort(albumSeed([oneTrack]));
      const { result } = await renderAlbum(dbl.port, albumResult, 1);

      act(() => result.current.onSaveAll());
      await waitFor(() => expect(dbl.started).toBe(1));

      expect(dbl.savedTitles()).toEqual(['A']);
      await act(async () => dbl.pending.splice(0).forEach((d) => d.resolve()));
      await waitFor(() => expect(result.current.savingAll).toBe(false));
    });
  });
});

describe('useAlbumDetailState — onTrackPress', () => {
  it('pushes the given detail route carrying the tapped track', async () => {
    const { push } = navigator;

    const track = unownedTrack(0);
    const { result } = await renderAlbum(savingPort(albumSeed([])).port);

    result.current.onTrackPress(track);

    expect(push).toHaveBeenCalledTimes(1);
    const href = pushedHref(push);
    expect(href.pathname).toBe('/discover/detail');
    expect(readDetailHandoff(href.params.handoff)?.tapped.title).toBe(track.title);
  });
});
