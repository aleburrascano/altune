import { asTrackId } from '@shared/catalog';
import { testOffline } from '@testing/fakes/offline/testOffline';
import { playerPinnedAudio } from '@/mobile/wiring/bridges/playerToOffline';

const TRACK = asTrackId('t1');
const PINNED_URI = 'file:///document/offline-audio/t1.mp3';

beforeEach(() => {
  testOffline.usePinnedStore.setState({
    entries: { t1: { trackId: TRACK, status: 'ready', uri: PINNED_URI, version: 'v1' } },
    queue: [],
    isWorking: false,
  });
});

describe('the player bridge to offline', () => {
  it('gives the player the file a pinned track plays from', () => {
    expect(playerPinnedAudio(testOffline).pinnedUri(TRACK, 'v1')).toBe(PINNED_URI);
  });

  it('gives the player nothing for a track that is not pinned', () => {
    expect(playerPinnedAudio(testOffline).pinnedUri(asTrackId('t2'))).toBeUndefined();
  });

  it('gives the player nothing when the pinned file is an older version of the audio', () => {
    expect(playerPinnedAudio(testOffline).pinnedUri(TRACK, 'v2')).toBeUndefined();
  });
});
