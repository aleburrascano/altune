import { asTrackId } from '@shared/catalog';
import { createTestPlaybackHttp } from '@testing/test/api';

const TRACK = asTrackId('t1');

describe('createPlaybackHttp', () => {
  it('answers pinnedUri from the pinned audio it was given', () => {
    const port = createTestPlaybackHttp({ pinnedUri: () => 'file:///pinned.mp3' });

    expect(port.pinnedUri(TRACK)).toBe('file:///pinned.mp3');
  });

  it('builds each port over its own pinned audio', () => {
    const first = createTestPlaybackHttp({ pinnedUri: () => 'file:///first.mp3' });
    const second = createTestPlaybackHttp({ pinnedUri: () => undefined });

    expect(first.pinnedUri(TRACK)).toBe('file:///first.mp3');
    expect(second.pinnedUri(TRACK)).toBeUndefined();
  });
});
