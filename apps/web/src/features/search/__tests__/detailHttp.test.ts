import { ContractError } from '@shared/failure';
import {
  artistAboutFactory,
  artistPageResponseFactory,
  artistSectionFactory,
  contentFetchFactory,
  foundItemFactory,
} from '@testing/factories';
import { emptyReply, jsonReply } from '@testing/scriptedFetch';
import { API_BASE, httpSearchPorts } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const STATUS_OK = 200;
const CLOCK_MS = 1000;
const SLASHED_SOURCE = { provider: 'deezer', externalId: 'a/1' };
const CHANNEL = 'UCmapleSailsChannel00001';
const CHANNEL_SOURCE = { provider: 'youtube', externalId: CHANNEL };
const VIEWS = 205716768;
const RATING = 4.5;
const VOTES = 3;

describe('the lists and the wrong-album report of a detail page over HTTP', () => {
  it('asks the related tracks of a track by its source', async () => {
    const { script, detail } = httpSearchPorts([jsonReply(STATUS_OK, contentFetchFactory.build())]);

    await detail.relatedTracks(SLASHED_SOURCE);

    expect(script.requests[0]?.url).toBe(`${API_BASE}/v1/discovery/tracks/deezer/a%2F1/related`);
  });

  it('asks the artist page of a YouTube channel by the channel id', async () => {
    const { script, detail } = httpSearchPorts([
      jsonReply(STATUS_OK, artistPageResponseFactory.build()),
    ]);

    await detail.artistPage(CHANNEL_SOURCE);

    expect(script.requests[0]?.url).toBe(`${API_BASE}/v1/search/artists/${CHANNEL}`);
  });

  it('reads the artist and its sections in the order the server sent, marking the ones it could not complete', async () => {
    const body = artistPageResponseFactory.build({
      artist: artistAboutFactory.build({
        audience: '1.77M monthly audience',
        views: VIEWS,
        description: 'Maple Sails is a band.',
        area: 'Canada',
        genres: ['surf rock'],
        rating: { value: RATING, votes: VOTES },
      }),
      sections: [
        artistSectionFactory.build({ kind: 'top_songs', items: [foundItemFactory.build()] }),
        artistSectionFactory.build({
          kind: 'eps',
          has_more: true,
          items: [foundItemFactory.build({ kind: 'album', title: 'Shore EP', record_type: 'ep' })],
        }),
      ],
      partial: ['eps', 'singles'],
    });
    const { detail } = httpSearchPorts([jsonReply(STATUS_OK, body)]);

    const page = await detail.artistPage(CHANNEL_SOURCE);

    expect(page.about).toEqual({
      name: 'Maple Sails',
      imageUrl: null,
      description: 'Maple Sails is a band.',
      audience: '1.77M monthly audience',
      views: VIEWS,
      area: 'Canada',
      genres: ['surf rock'],
      rating: { value: RATING, votes: VOTES },
    });
    expect(
      page.sections.map((section) => [
        section.kind,
        section.items.map((item) => item.title),
        section.partial,
      ]),
    ).toEqual([
      ['top_songs', ['First Light'], false],
      ['eps', ['Shore EP'], true],
    ]);
  });

  it('leaves out a section of a kind it does not know', async () => {
    const body = {
      ...artistPageResponseFactory.build(),
      sections: [
        { ...artistSectionFactory.build({ items: [foundItemFactory.build()] }), kind: 'remixes' },
        artistSectionFactory.build({ kind: 'live', items: [foundItemFactory.build()] }),
      ],
    };
    const { detail } = httpSearchPorts([jsonReply(STATUS_OK, body)]);

    const page = await detail.artistPage(CHANNEL_SOURCE);

    expect(page.sections.map((section) => section.kind)).toEqual(['live']);
  });

  it('refuses an artist page without its sections, naming the field', async () => {
    const { detail } = httpSearchPorts([
      jsonReply(STATUS_OK, { artist: artistAboutFactory.build(), partial: [] }),
    ]);

    const failure = await detail.artistPage(CHANNEL_SOURCE).catch((error: unknown) => error);

    expect(failure).toBeInstanceOf(ContractError);
    expect(failure).toMatchObject({ at: 'artist-page.sections' });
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
