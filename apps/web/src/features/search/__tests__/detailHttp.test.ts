import { artistContentFactory, contentFetchFactory } from '@testing/factories';
import { emptyReply, jsonReply } from '@testing/scriptedFetch';
import { API_BASE, httpSearchPorts } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const STATUS_OK = 200;
const CLOCK_MS = 1000;
const SLASHED_SOURCE = { provider: 'deezer', externalId: 'a/1' };

describe('the lists and the wrong-album report of a detail page over HTTP', () => {
  it('asks the related tracks of a track by its source', async () => {
    const { script, detail } = httpSearchPorts([jsonReply(STATUS_OK, contentFetchFactory.build())]);

    await detail.relatedTracks(SLASHED_SOURCE);

    expect(script.requests[0]?.url).toBe(`${API_BASE}/v1/discovery/tracks/deezer/a%2F1/related`);
  });

  it('asks the content of an artist with fifty albums and ten top tracks', async () => {
    const { script, detail } = httpSearchPorts([
      jsonReply(STATUS_OK, artistContentFactory.build()),
    ]);

    await detail.artistContent(SLASHED_SOURCE);

    expect(script.requests[0]?.url).toBe(
      `${API_BASE}/v1/discovery/artists/deezer/a%2F1/content?albums_limit=50&tracks_limit=10`,
    );
  });

  it('encodes the ids in the path and maps a provider that is still working', async () => {
    const { script, detail } = httpSearchPorts([
      jsonReply(STATUS_OK, contentFetchFactory.build({ status: 'pending' })),
    ]);

    const list = await detail.albumTracks(SLASHED_SOURCE, {
      title: 'Dawn',
      artist: null,
    });

    expect(script.requests[0]?.url).toBe(
      `${API_BASE}/v1/discovery/albums/deezer/a%2F1/tracks?title=Dawn`,
    );
    expect(list.outcome).toBe('pending');
  });

  it('maps any other provider status, even a new one, to failed', async () => {
    const { detail } = httpSearchPorts([
      jsonReply(STATUS_OK, { ...contentFetchFactory.build(), status: 'brand_new' }),
    ]);

    const list = await detail.relatedTracks(SLASHED_SOURCE);

    expect(list.outcome).toBe('failed');
  });

  it('sends a wrong-album report as an event with an id and a time', async () => {
    const { script, detail } = httpSearchPorts([emptyReply()], () => CLOCK_MS);

    await detail.reportWrongAlbum({
      eventId: 'event-1',
      searchId: 's-1',
      kind: 'track',
      provider: 'deezer',
      externalId: '100',
      resultSignature: 'sig-1',
    });

    expect(script.requests[0]).toMatchObject({
      method: 'POST',
      url: `${API_BASE}/v1/discovery/events`,
    });
    expect(script.requests[0]?.body).toEqual({
      type: 'wrong_album',
      event_id: 'event-1',
      client_occurred_at: '1970-01-01T00:00:01.000Z',
      search_id: 's-1',
      payload: {
        kind: 'track',
        provider: 'deezer',
        external_id: '100',
        result_signature: 'sig-1',
      },
    });
  });

  it('leaves search_id out of a wrong-album report from a page that did not come from a search', async () => {
    const { script, detail } = httpSearchPorts([emptyReply()], () => CLOCK_MS);

    await detail.reportWrongAlbum({
      eventId: 'event-2',
      searchId: null,
      kind: 'track',
      provider: null,
      externalId: null,
      resultSignature: null,
    });

    expect(script.requests[0]?.body).toEqual({
      type: 'wrong_album',
      event_id: 'event-2',
      client_occurred_at: '1970-01-01T00:00:01.000Z',
      payload: { kind: 'track', provider: null, external_id: null },
    });
  });
});
