import { listTracksResponseFactory, trackDtoFactory } from '@testing/factories';
import { jsonReply } from '@testing/scriptedFetch';
import { httpSearchPorts } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const STATUS_OK = 200;
const LIBRARY_TOTAL = 2;

describe('the library tracks of an album or artist', () => {
  it('reads each track, and reads a status it does not know as unknown', async () => {
    const { detail } = httpSearchPorts([
      jsonReply(STATUS_OK, {
        ...listTracksResponseFactory.build({ total: LIBRARY_TOTAL, has_more: true }),
        items: [
          trackDtoFactory.build({ id: 't-1', acquisition_status: 'ready' }),
          { ...trackDtoFactory.build({ id: 't-2' }), acquisition_status: 'paused' },
        ],
      }),
    ]);

    const page = await detail.libraryTracks({ by: 'album', identityKey: 'album-key' });

    expect(page.total).toBe(LIBRARY_TOTAL);
    expect(page.hasMore).toBe(true);
    expect(page.items.map((track) => [track.id, track.status])).toEqual([
      ['t-1', 'ready'],
      ['t-2', 'unknown'],
    ]);
  });
});
