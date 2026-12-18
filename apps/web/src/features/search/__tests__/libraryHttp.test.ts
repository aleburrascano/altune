import { listTracksResponseFactory, trackDtoFactory } from '@testing/factories';
import { acceptedReply, jsonReply } from '@testing/scriptedFetch';
import { API_BASE, httpSearchPorts } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const STATUS_OK = 200;
const LIBRARY_TOTAL = 2;
const STATUS_CREATED = 201;
const SLASHED_SOURCE = { provider: 'deezer', externalId: 'a/1' };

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

describe('what the library calls ask the server', () => {
  it('saves a track with a POST to the tracks address', async () => {
    const { script, library } = httpSearchPorts([
      jsonReply(STATUS_CREATED, trackDtoFactory.build()),
    ]);

    await library.addTrack({
      title: 'T',
      artist: 'A',
      album: null,
      artworkUrl: null,
      durationSeconds: null,
      isrc: null,
      genre: null,
      year: null,
      trackNumber: null,
      mbid: null,
      explicit: null,
      featuredArtists: [],
      sources: [SLASHED_SOURCE],
    });

    expect(script.requests[0]).toMatchObject({ method: 'POST', url: `${API_BASE}/v1/tracks` });
  });

  it('asks for the library tracks of an album by its identity key', async () => {
    const track = trackDtoFactory.build({ acquisition_status: 'failed' });
    const { script, detail } = httpSearchPorts([
      jsonReply(STATUS_OK, listTracksResponseFactory.build({ items: [track], total: 1 })),
    ]);

    const page = await detail.libraryTracks({
      by: 'album',
      identityKey: 'album-key',
    });

    expect(script.requests[0]?.url).toBe(`${API_BASE}/v1/tracks?limit=100&album_key=album-key`);
    expect(page.items[0]).toMatchObject({ id: 'track-1', status: 'failed' });
  });

  it('asks for the library tracks of an artist by its identity key', async () => {
    const { script, detail } = httpSearchPorts([
      jsonReply(STATUS_OK, listTracksResponseFactory.build()),
    ]);

    await detail.libraryTracks({ by: 'artist', identityKey: 'artist-key' });

    expect(script.requests[0]?.url).toContain('artist_key=artist-key');
  });

  it('saves a track with its sources and reads back the new id and status', async () => {
    const { script, library } = httpSearchPorts([
      jsonReply(
        STATUS_CREATED,
        trackDtoFactory.build({ id: 'new-1', acquisition_status: 'pending' }),
      ),
    ]);

    const saved = await library.addTrack({
      title: 'First Light',
      artist: 'Ada',
      album: null,
      artworkUrl: null,
      durationSeconds: null,
      isrc: null,
      genre: null,
      year: null,
      trackNumber: null,
      mbid: null,
      explicit: null,
      featuredArtists: ['Bo'],
      sources: [SLASHED_SOURCE],
    });

    expect(saved).toEqual({ id: 'new-1', status: 'pending' });
    expect(script.requests[0]).toMatchObject({ method: 'POST', url: `${API_BASE}/v1/tracks` });
    expect(script.requests[0]?.body).toMatchObject({
      title: 'First Light',
      featured_artists: [{ name: 'Bo' }],
      sources: [{ provider: 'deezer', external_id: 'a/1' }],
    });
  });

  it('retries a failed download by track id', async () => {
    const { script, library } = httpSearchPorts([acceptedReply()]);

    await library.retryDownload('t/1');

    expect(script.requests[0]).toMatchObject({ method: 'POST' });
    expect(script.requests[0]?.url).toBe(`${API_BASE}/v1/tracks/t%2F1/retry`);
  });
});
