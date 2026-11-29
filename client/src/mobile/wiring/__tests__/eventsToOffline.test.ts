import { asTrackId } from '@shared/catalog';
import { testOffline } from '@testing/fakes/offline/testOffline';
import { eventEffects } from '@/mobile/wiring/bridges/eventsToOffline';

const TRACK = asTrackId('t1');

beforeEach(() => {
  testOffline.usePinnedStore.setState({ entries: {}, queue: [], isWorking: false });
});

describe('the events bridge to offline', () => {
  it('downloads again a pinned track whose audio the server replaced', () => {
    testOffline.usePinnedStore.setState({
      entries: { t1: { trackId: TRACK, status: 'ready', uri: 'file:///stale.mp3' } },
    });

    eventEffects(testOffline).audioReplaced(TRACK);

    expect(testOffline.usePinnedStore.getState().entries['t1']?.status).toBe('downloading');
  });

  it('does not start downloading a track the user never pinned', () => {
    eventEffects(testOffline).audioReplaced(TRACK);

    expect(testOffline.usePinnedStore.getState().entries).toEqual({});
  });
});
