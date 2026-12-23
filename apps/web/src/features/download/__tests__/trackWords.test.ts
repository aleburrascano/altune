import { trackWords } from '@features/download/core/trackWords';
import { describe, expect, it } from 'vitest';

describe('what a song is called in its row, the heading and its buttons', () => {
  it('is its own title', () => {
    expect(trackWords('First Light')).toEqual({
      title: 'First Light',
      heading: 'Downloading "First Light"',
      retry: 'Retry downloading First Light',
      dismiss: 'Dismiss First Light',
    });
  });

  it('is a plain word when the server sent no title', () => {
    expect(trackWords(null)).toEqual({
      title: 'Song',
      heading: 'Downloading "song"',
      retry: 'Retry downloading this song',
      dismiss: 'Dismiss this song',
    });
  });
});
