import { renderHook } from '@testing-library/react-native';

import { asTrackId } from '@shared/catalog';
import { testOffline } from '@testing/fakes/offline/testOffline';
import { settingsDownloads } from '@/mobile/wiring/bridges/settingsToOffline';

beforeEach(() => {
  testOffline.usePinnedStore.setState({
    entries: {},
    queue: [],
    isWorking: false,
    lastUnpinAll: undefined,
  });
});

describe('the settings bridge to offline', () => {
  it('reports whether downloads are supported on this platform', () => {
    expect(settingsDownloads(testOffline).supported).toBe(testOffline.supported);
  });

  it('measures the bytes the offline store holds on disk', () => {
    expect(settingsDownloads(testOffline).bytes()).toBe(testOffline.pinnedBytes());
  });

  it('lets settings remove every download through the offline store and read the outcome', () => {
    testOffline.usePinnedStore.setState({
      entries: { t1: { trackId: asTrackId('t1'), status: 'failed' } },
    });
    const { store } = settingsDownloads(testOffline);
    const { result } = renderHook(() => store((state) => state.unpinAll));

    const outcome = result.current();

    expect(outcome).toBe('all-removed');
    expect(testOffline.usePinnedStore.getState().lastUnpinAll).toBe('all-removed');
  });
});
