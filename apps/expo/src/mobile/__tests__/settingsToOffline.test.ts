import { renderHook } from '@testing-library/react-native';
import { useStore } from 'zustand';

import { asTrackId } from '@shared/catalog';
import { testOffline } from '@testing/fakes/offline/testOffline';
import { settingsDownloads } from '@/mobile/bridges/settingsToOffline';

const MEASURED_BYTES = 4096;

beforeEach(() => {
  testOffline.pinnedStore.setState({
    entries: {},
    queue: [],
    isWorking: false,
    lastUnpinAll: undefined,
  });
});

describe('the settings bridge to offline', () => {
  it('reports whether downloads are supported on this platform', () => {
    expect(settingsDownloads(testOffline).supported).toBe(true);
    expect(settingsDownloads({ ...testOffline, supported: false }).supported).toBe(false);
  });

  it('measures the bytes the offline store holds on disk', () => {
    const downloads = settingsDownloads({ ...testOffline, pinnedBytes: () => MEASURED_BYTES });

    expect(downloads.bytes()).toBe(MEASURED_BYTES);
  });

  it('lets settings remove every download through the offline store and read the outcome', () => {
    testOffline.pinnedStore.setState({
      entries: { t1: { trackId: asTrackId('t1'), status: 'failed' } },
    });
    const { store } = settingsDownloads(testOffline);
    const { result } = renderHook(() => useStore(store, (state) => state.unpinAll));

    const outcome = result.current();

    expect(outcome).toBe('all-removed');
    expect(testOffline.pinnedStore.getState().lastUnpinAll).toBe('all-removed');
  });
});
