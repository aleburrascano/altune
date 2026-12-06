import { fileSystemDouble } from '@testing/fakes/files/expoFileSystemDouble';
import { asTrackId } from '@shared/catalog';
import { runSignOutCleanups } from '@testing/testServices';
import { networkOff } from '@testing/networkOff';
import { createTestOffline } from '@features/offline/__tests__/fakes';

const __fs = fileSystemDouble;

const INDEX_URI = 'file:///document/offline/pinned.json';
const AUDIO_URI = 'file:///document/offline-audio/t1.mp3';
const FIRST = asTrackId('t1');

function seedDownloadOnDisk(): void {
  __fs.seedFile(AUDIO_URI, 'audio-bytes');
  __fs.seedFile(
    INDEX_URI,
    JSON.stringify({ t1: { trackId: FIRST, status: 'ready', uri: AUDIO_URI, version: 'v1' } }),
  );
}

describe('downloads on a device with no connection', () => {
  it('[offline:list-downloads] lists the downloaded tracks at launch from the device index', () => {
    seedDownloadOnDisk();
    networkOff();

    const { offline } = createTestOffline();

    expect(offline.pinnedStore.getState().entries['t1']).toMatchObject({
      status: 'ready',
      uri: AUDIO_URI,
    });
    expect(offline.resolvePinnedUri(FIRST)).toBe(AUDIO_URI);
    offline.dispose();
  });

  it('[offline:remove-download] removes a download from the device and the list', () => {
    seedDownloadOnDisk();
    networkOff();
    const { offline } = createTestOffline();

    offline.pinnedStore.getState().unpin(FIRST);

    expect(offline.pinnedStore.getState().entries['t1']).toBeUndefined();
    expect(__fs.readFile(AUDIO_URI)).toBeUndefined();
    offline.dispose();
  });

  it('[offline:sign-out-clears-downloads] clears every download when the user signs out', () => {
    seedDownloadOnDisk();
    networkOff();
    const { offline } = createTestOffline();

    runSignOutCleanups();

    expect(offline.pinnedStore.getState().entries).toEqual({});
    expect(__fs.readFile(AUDIO_URI)).toBeUndefined();
    offline.dispose();
  });
});
