import { asTrackId } from '@shared/catalog';
import { testOffline } from '@testing/fakes/offline/testOffline';
import { libraryOffline } from '@/mobile/bridges/libraryToOffline';

const TRACK = asTrackId('t1');

beforeEach(() => {
  testOffline.pinnedStore.setState({ entries: {}, queue: [], isWorking: false });
});

describe('the library bridge to offline', () => {
  it('reports whether downloads are supported on this platform', () => {
    expect(libraryOffline(testOffline).supported).toBe(true);
    expect(libraryOffline({ ...testOffline, supported: false }).supported).toBe(false);
  });

  it('hands library the pinned entries of the offline store', () => {
    testOffline.pinnedStore.setState({
      entries: { t1: { trackId: TRACK, status: 'ready', uri: 'file:///t1.mp3' } },
    });

    const status = libraryOffline(testOffline).store.getState().entries['t1']?.status;

    expect(status).toBe('ready');
  });

  it('lets library unpin a track through the offline store', () => {
    testOffline.pinnedStore.setState({
      entries: { t1: { trackId: TRACK, status: 'failed' } },
    });

    libraryOffline(testOffline).store.getState().unpin(TRACK);

    expect(testOffline.pinnedStore.getState().entries['t1']).toBeUndefined();
  });
});
