import { act, renderHook } from '@testing-library/react-native';
import { fakeOf } from '@testing/typedDoubles';
import type { DiscoveryResult } from '@shared/catalog';
import { discoveryResultFactory } from '@testing/factories';
import { runSignOutCleanups, TestServices } from '@testing/test/services';

import { useAlbumSaveAll } from '@features/search/view/album/useSaveAll';
import { SAVE_ALL_CONCURRENCY } from '@features/search/core/saveTrack';
const SENT_TWICE = 2;
const SETTLE_GUARD_LIMIT = 50;
const ALBUM_TRACK_COUNT = 12;
const THIRD_TRACK_INDEX = 2;

const album: DiscoveryResult = discoveryResultFactory.build({
  kind: 'album',
  title: 'Album',
  subtitle: 'Artist',
  image_url: null,
  confidence: 'high',
  sources: [],
  extras: {},
});

function track(i: number): DiscoveryResult {
  return discoveryResultFactory.build({
    kind: 'track',
    title: `Track ${i}`,
    subtitle: 'Artist',
    image_url: null,
    confidence: 'high',
    sources: [],
    extras: {},
  });
}

function fakeSave(
  mutateAsync: (request: never) => Promise<void>,
): Parameters<typeof useAlbumSaveAll>[0]['save'] {
  return fakeOf<Parameters<typeof useAlbumSaveAll>[0]['save']>({
    mutate: jest.fn(),
    mutateAsync,
    isPending: false,
  });
}

function saveDouble() {
  let active = 0;
  let maxConcurrent = 0;
  const pending: (() => void)[] = [];
  const mutateAsync = jest.fn(() => {
    active += 1;
    maxConcurrent = Math.max(maxConcurrent, active);
    return new Promise<void>((resolve) => {
      pending.push(() => {
        active -= 1;
        resolve();
      });
    });
  });
  return {
    save: fakeSave(mutateAsync),
    mutateAsync,
    pending,
    get maxConcurrent() {
      return maxConcurrent;
    },
  };
}

async function flush(): Promise<void> {
  await Promise.resolve();
  await Promise.resolve();
}

async function settleAll(dbl: ReturnType<typeof saveDouble>): Promise<void> {
  for (let guard = 0; guard < SETTLE_GUARD_LIMIT; guard += 1) {
    await flush();
    if (dbl.pending.length === 0) return;
    dbl.pending.splice(0).forEach((resolve) => resolve());
  }
}

describe('useAlbumSaveAll', () => {
  it('bounds concurrent saves to SAVE_ALL_CONCURRENCY', async () => {
    const dbl = saveDouble();
    const candidates = Array.from({ length: ALBUM_TRACK_COUNT }, (_, i) => track(i));
    const { result } = renderHook(
      () => useAlbumSaveAll({ album, candidates, libraryComplete: true, save: dbl.save }),
      { wrapper: TestServices },
    );

    await act(async () => {
      result.current.onSaveAll();
      await settleAll(dbl);
    });

    expect(dbl.mutateAsync).toHaveBeenCalledTimes(ALBUM_TRACK_COUNT);
    expect(dbl.maxConcurrent).toBe(SAVE_ALL_CONCURRENCY);
  });

  it('ignores a second onSaveAll while a batch is in flight', async () => {
    const dbl = saveDouble();
    const candidates = [track(0), track(1)];
    const { result } = renderHook(
      () => useAlbumSaveAll({ album, candidates, libraryComplete: true, save: dbl.save }),
      { wrapper: TestServices },
    );

    await act(async () => {
      result.current.onSaveAll();
      result.current.onSaveAll();
      await flush();
    });

    expect(dbl.mutateAsync).toHaveBeenCalledTimes(candidates.length);
    expect(result.current.savingAll).toBe(true);
    expect(result.current.isSavingInBatch(track(0))).toBe(true);

    await act(async () => {
      await settleAll(dbl);
    });

    expect(result.current.savingAll).toBe(false);
    expect(result.current.isSavingInBatch(track(0))).toBe(false);
  });

  it('does nothing until the library is complete', async () => {
    const dbl = saveDouble();
    const { result } = renderHook(
      () =>
        useAlbumSaveAll({
          album,
          candidates: [track(0)],
          libraryComplete: false,
          save: dbl.save,
        }),
      { wrapper: TestServices },
    );

    await act(async () => {
      result.current.onSaveAll();
      await flush();
    });

    expect(dbl.mutateAsync).not.toHaveBeenCalled();
  });
});

describe('useAlbumSaveAll batch outcome', () => {
  it('reports saved and failed counts, and a retry sends only the failed tracks', async () => {
    const failing = new Set(['Track 1', 'Track 2']);
    const mutateAsync = jest.fn((req: SaveRequest) =>
      failing.has(req.body.title) ? Promise.reject(new Error('boom')) : Promise.resolve(),
    );
    const save = fakeSave(mutateAsync);
    const candidates = [track(0), track(1), track(THIRD_TRACK_INDEX)];
    const { result } = renderHook(
      () => useAlbumSaveAll({ album, candidates, libraryComplete: true, save }),
      { wrapper: TestServices },
    );
    expect(result.current.lastBatch).toBeNull();

    await act(async () => {
      result.current.onSaveAll();
      await flush();
    });
    expect(result.current.lastBatch).toEqual({ saved: 1, failed: 2 });

    failing.clear();
    mutateAsync.mockClear();
    await act(async () => {
      result.current.onSaveAll();
      await flush();
    });

    expect(mutateAsync.mock.calls.map(([req]) => req.body.title)).toEqual(['Track 1', 'Track 2']);
    expect(result.current.lastBatch).toEqual({ saved: 2, failed: 0 });
  });
});

describe('useAlbumSaveAll across sign-out', () => {
  it('stops issuing saves for queued tracks once the session ends', async () => {
    const dbl = saveDouble();
    const { result } = renderHook(
      () =>
        useAlbumSaveAll({
          album,
          candidates: Array.from({ length: 8 }, (_, i) => track(i)),
          libraryComplete: true,
          save: dbl.save,
        }),
      { wrapper: TestServices },
    );

    await act(async () => {
      result.current.onSaveAll();
      await flush();
    });
    expect(dbl.mutateAsync).toHaveBeenCalledTimes(SAVE_ALL_CONCURRENCY);

    await act(async () => {
      runSignOutCleanups();
      await settleAll(dbl);
    });

    expect(dbl.mutateAsync).toHaveBeenCalledTimes(SAVE_ALL_CONCURRENCY);
  });
});

interface SaveAllProps {
  candidates: readonly DiscoveryResult[];
}
interface SaveBody {
  title: string;
}
interface SaveRequest {
  body: SaveBody;
}
interface SaveAllHandle {
  current: { onSaveAll: () => void };
}

function recordingSave() {
  const titles: string[] = [];
  async function mutateAsync(request: SaveRequest): Promise<void> {
    titles.push(request.body.title);
  }
  return { save: fakeSave(mutateAsync), titles };
}

describe('useAlbumSaveAll after the library catches up', () => {
  function ownedTrackResult(i: number): DiscoveryResult {
    return {
      ...track(i),
      extras: { track_id: `owned-${i}`, acquisition_status: 'ready' },
    };
  }

  function renderSaveAll(save: ReturnType<typeof recordingSave>['save']) {
    return renderHook(
      ({ candidates }: SaveAllProps) =>
        useAlbumSaveAll({ album, candidates, libraryComplete: true, save }),
      { initialProps: { candidates: [track(0)] }, wrapper: TestServices },
    );
  }

  async function saveAllAndSettle(result: SaveAllHandle): Promise<void> {
    await act(async () => {
      result.current.onSaveAll();
      await flush();
    });
  }

  it('saves a track again when it was saved, then owned, then deleted from the library', async () => {
    const recorder = recordingSave();
    const { result, rerender } = renderSaveAll(recorder.save);
    await saveAllAndSettle(result);

    rerender({ candidates: [ownedTrackResult(0)] });
    rerender({ candidates: [track(0)] });
    await saveAllAndSettle(result);

    expect(recorder.titles).toEqual(['Track 0', 'Track 0']);
  });

  it('does not save a track again while the library still owns it', async () => {
    const recorder = recordingSave();
    const { result, rerender } = renderSaveAll(recorder.save);
    await saveAllAndSettle(result);

    rerender({ candidates: [ownedTrackResult(0)] });
    await saveAllAndSettle(result);

    expect(recorder.titles).toEqual(['Track 0']);
  });

  it('saves a track again after it became owned while its batch was in flight, then was deleted', async () => {
    const dbl = saveDouble();
    const { result, rerender } = renderSaveAll(dbl.save);

    await act(async () => {
      result.current.onSaveAll();
      await flush();
    });
    rerender({ candidates: [ownedTrackResult(0)] });
    await act(async () => {
      await settleAll(dbl);
    });
    rerender({ candidates: [track(0)] });
    await act(async () => {
      result.current.onSaveAll();
      await flush();
    });

    expect(dbl.mutateAsync).toHaveBeenCalledTimes(SENT_TWICE);
  });
});
