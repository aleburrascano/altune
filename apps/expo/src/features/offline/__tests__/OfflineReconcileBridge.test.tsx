import { act, render } from '@testing-library/react-native';
import { fileSystemDouble } from '@testing/fakes/files/expoFileSystemDouble';

import type { PinnedEntry } from '@features/offline/core/pinned/entry';
import { OfflineReconcileBridge } from '@features/offline/view/OfflineReconcileBridge';
import { createTestOffline } from '@features/offline/__tests__/fakes';
import { asTrackId, type TrackId } from '@shared/catalog';
import { signInTestUser } from '@testing/signInTestUser';

const { offline } = createTestOffline();
const { pinnedStore } = offline;

afterAll(() => offline.dispose());

function ConnectedBridge() {
  const reconcile = pinnedStore((s) => s.reconcile);
  return <OfflineReconcileBridge reconcile={reconcile} />;
}

const { __http } = require('@testing/doubles/fetch.js');

const __fs = fileSystemDouble;

const AUDIO_DIR = 'file:///document/offline-audio';

function audioUri(trackId: string): string {
  return `${AUDIO_DIR}/${trackId}.mp3`;
}

interface StoreOverrides {
  entries: Record<string, PinnedEntry>;
  queue: TrackId[];
  isWorking: boolean;
}

function resetStore(overrides: Partial<StoreOverrides> = {}): void {
  pinnedStore.setState({ entries: {}, queue: [], isWorking: false, ...overrides });
}

beforeEach(async () => {
  resetStore();
  await signInTestUser();
  __http.reply('POST /v1/audio-urls', { json: { urls: [] } });
});

describe('OfflineReconcileBridge', () => {
  it('renders nothing', () => {
    const { toJSON } = render(<ConnectedBridge />);

    expect(toJSON()).toBeNull();
  });

  it('is the only thing that turns reconcile on: a stale ready entry stays trusted until this mounts', () => {
    resetStore({
      entries: { stale: { trackId: asTrackId('stale'), status: 'ready', uri: 'gone' } },
      isWorking: true,
    });
    expect(pinnedStore.getState().entries['stale']).toEqual({
      trackId: 'stale',
      status: 'ready',
      uri: 'gone',
    });

    render(<ConnectedBridge />);

    expect(pinnedStore.getState().entries['stale']).toBeUndefined();
  });

  it('reconciles once on mount and does not pick up a later disk change without a remount', () => {
    resetStore({
      entries: { flaky: { trackId: asTrackId('flaky'), status: 'queued' } },
      isWorking: true,
    });

    render(<ConnectedBridge />);
    expect(pinnedStore.getState().entries['flaky']).toEqual({
      trackId: 'flaky',
      status: 'queued',
    });

    __fs.seedFile(audioUri('flaky'), 'audio-bytes');
    act(() => {
      pinnedStore.setState({ isWorking: false });
    });

    expect(pinnedStore.getState().entries['flaky']).toEqual({
      trackId: 'flaky',
      status: 'queued',
    });
  });

  it('reconciles exactly once per launch: a forced re-render of the mounted bridge does not call it again', () => {
    const realReconcile = pinnedStore.getState().reconcile;
    const reconcileSpy = jest.fn(realReconcile);
    pinnedStore.setState({ reconcile: reconcileSpy });

    const { rerender } = render(<ConnectedBridge />);
    rerender(<ConnectedBridge />);
    rerender(<ConnectedBridge />);

    expect(reconcileSpy).toHaveBeenCalledTimes(1);

    pinnedStore.setState({ reconcile: realReconcile });
  });

  it('remounting reconciles again without corrupting a still-healthy entry', () => {
    __fs.seedFile(audioUri('healthy'), 'audio-bytes');
    resetStore({
      entries: {
        healthy: { trackId: asTrackId('healthy'), status: 'ready', uri: 'stale-but-real' },
      },
      isWorking: true,
    });

    const { unmount } = render(<ConnectedBridge />);
    const afterFirst = pinnedStore.getState().entries['healthy'];
    unmount();

    render(<ConnectedBridge />);
    const afterSecond = pinnedStore.getState().entries['healthy'];

    expect(afterSecond).toEqual(afterFirst);
    expect(afterSecond).toEqual({ trackId: 'healthy', status: 'ready', uri: audioUri('healthy') });
  });
});
