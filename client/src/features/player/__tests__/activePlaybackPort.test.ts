import { asTrackId } from '@shared/catalog';
import { createPlaybackHttp } from '@features/player/adapters/http/playbackHttp';

const TRACK = asTrackId('t1');

describe('createPlaybackHttp', () => {
  it('answers pinnedUri from the pinned audio it was given', () => {
    const port = createPlaybackHttp({ pinnedUri: () => 'file:///pinned.mp3' });

    expect(port.pinnedUri(TRACK)).toBe('file:///pinned.mp3');
  });

  it('builds each port over its own pinned audio', () => {
    const first = createPlaybackHttp({ pinnedUri: () => 'file:///first.mp3' });
    const second = createPlaybackHttp({ pinnedUri: () => undefined });

    expect(first.pinnedUri(TRACK)).toBe('file:///first.mp3');
    expect(second.pinnedUri(TRACK)).toBeUndefined();
  });
});
