import { ApiError, ContractError, HTTP_CLIENT_ERROR_STATUS } from '@shared/failure';
import {
  albumFactory,
  albumPageResponseFactory,
  albumTrackFactory,
  artistAboutFactory,
  artistPageResponseFactory,
  artistSectionFactory,
  contentFetchFactory,
  foundItemFactory,
  problemFactory,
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
const ALBUM = 'MPREb_dawnAlbum01';
const ALBUM_SOURCE = { provider: 'youtube', externalId: ALBUM };
const YEAR = 2019;
const LENGTH = 255;
const COVER = 'https://lh3.googleusercontent.com/lowWater=w544-h544-l90-rj';
const HTTP_NOT_FOUND = 404;
const HTTP_BAD_GATEWAY = 502;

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
          items: [foundItemFactory.build({ kind: 'album', title: 'Shore EP' })],
        }),
      ],
      partial: ['eps', 'singles'],
    });
    const { detail } = httpSearchPorts([jsonReply(STATUS_OK, body)]);

    const page = await detail.artistPage(CHANNEL_SOURCE);

    expect(page.about).toEqual({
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

  it('reads the albums the artist appears on as their own section', async () => {
    const body = {
      ...artistPageResponseFactory.build(),
      sections: [
        artistSectionFactory.build({ kind: 'albums', items: [foundItemFactory.build()] }),
        artistSectionFactory.build({ kind: 'appears_on', items: [foundItemFactory.build()] }),
      ],
    };
    const { detail } = httpSearchPorts([jsonReply(STATUS_OK, body)]);

    const page = await detail.artistPage(CHANNEL_SOURCE);

    expect(page.sections.map((section) => section.kind)).toEqual(['albums', 'appears_on']);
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

  it('maps a provider that is still working to pending', async () => {
    const { detail } = httpSearchPorts([
      jsonReply(STATUS_OK, contentFetchFactory.build({ status: 'pending' })),
    ]);

    const list = await detail.relatedTracks(SLASHED_SOURCE);

    expect(list.outcome).toBe('pending');
  });

  it('asks the album page of a YouTube Music album by its id', async () => {
    const { script, detail } = httpSearchPorts([
      jsonReply(STATUS_OK, albumPageResponseFactory.build()),
    ]);

    await detail.albumPage(ALBUM_SOURCE);

    expect(script.requests[0]?.url).toBe(`${API_BASE}/v1/search/albums/${ALBUM}`);
  });

  it('reads the album and its tracks in the order the server sent, each track filled from the album', async () => {
    const body = albumPageResponseFactory.build({
      album: albumFactory.build({
        title: 'Low Water',
        artists: ['Maple Sails', 'Dune Lanterns'],
        year: YEAR,
        release_type: 'live',
        explicit: true,
        image_url: COVER,
        label: 'Harbour Records',
        genres: ['surf rock'],
        rating: { value: RATING, votes: VOTES },
        copyright: '2019 Harbour Records',
        identity_key: 'low water|maple sails dune lanterns',
        favorite_key: 'maple sails dune lanterns|low water',
      }),
      tracks: [
        albumTrackFactory.build({
          title: 'Tide Pool (feat. Guest Tide)',
          artists: ['Maple Sails', 'Guest Tide'],
          duration_seconds: LENGTH,
          track_number: 2,
          explicit: true,
          owned: { track_id: 'lib-2', status: 'pending' },
        }),
        albumTrackFactory.build({ title: 'Harbour Song 3', track_number: 3 }),
      ],
    });
    const { detail } = httpSearchPorts([jsonReply(STATUS_OK, body)]);

    const page = await detail
      .albumPage(ALBUM_SOURCE)
      .catch((error: unknown) => expect.fail(`the album page was refused: ${String(error)}`));

    expect(page?.about).toEqual({
      title: 'Low Water',
      artists: ['Maple Sails', 'Dune Lanterns'],
      year: YEAR,
      releaseType: 'live',
      explicit: true,
      imageUrl: COVER,
      label: 'Harbour Records',
      genres: ['surf rock'],
      rating: { value: RATING, votes: VOTES },
      copyright: '2019 Harbour Records',
      sources: [{ provider: 'youtube', externalId: 'MPREb_dawnAlbum01' }],
      links: [{ provider: 'youtube', url: 'https://music.youtube.com/browse/MPREb_dawnAlbum01' }],
      identityKey: 'low water|maple sails dune lanterns',
      favoriteKey: 'maple sails dune lanterns|low water',
    });
    expect(page?.tracks[0]).toMatchObject({
      kind: 'track',
      title: 'Tide Pool (feat. Guest Tide)',
      subtitle: 'Maple Sails, Guest Tide',
      album: 'Low Water',
      year: YEAR,
      imageUrl: COVER,
      durationSeconds: LENGTH,
      trackNumber: 2,
      explicit: true,
      sources: [{ provider: 'youtube', externalId: 'dawnSong001' }],
      ownedTrackId: 'lib-2',
      ownedStatus: 'pending',
    });
    expect(page?.tracks[1]).toMatchObject({
      title: 'Harbour Song 3',
      durationSeconds: null,
      ownedTrackId: null,
      ownedStatus: null,
    });
  });

  it('leaves a release type it does not know out', async () => {
    const body = {
      ...albumPageResponseFactory.build(),
      album: { ...albumFactory.build(), release_type: 'mixtape' },
    };
    const { detail } = httpSearchPorts([jsonReply(STATUS_OK, body)]);

    const page = await detail.albumPage(ALBUM_SOURCE);

    expect(page?.about.releaseType).toBeNull();
  });

  it('answers no page for an album the server has no page for, or an id it refuses', async () => {
    const { detail } = httpSearchPorts([
      jsonReply(
        HTTP_NOT_FOUND,
        problemFactory.build({ code: 'discovery.content_unserved', status: HTTP_NOT_FOUND }),
      ),
      jsonReply(
        HTTP_CLIENT_ERROR_STATUS,
        problemFactory.build({ code: 'discovery.invalid_param', status: HTTP_CLIENT_ERROR_STATUS }),
      ),
    ]);

    expect(await detail.albumPage(ALBUM_SOURCE)).toBeNull();
    expect(await detail.albumPage(ALBUM_SOURCE)).toBeNull();
  });

  it('rejects when YouTube fails, so the page can offer a retry', async () => {
    const { detail } = httpSearchPorts([
      jsonReply(
        HTTP_BAD_GATEWAY,
        problemFactory.build({ code: 'discovery.provider_error', status: HTTP_BAD_GATEWAY }),
      ),
    ]);

    await expect(detail.albumPage(ALBUM_SOURCE)).rejects.toBeInstanceOf(ApiError);
  });

  it('refuses an album page without its tracks, naming the field', async () => {
    const { detail } = httpSearchPorts([jsonReply(STATUS_OK, { album: albumFactory.build() })]);

    const failure = await detail.albumPage(ALBUM_SOURCE).catch((error: unknown) => error);

    expect(failure).toBeInstanceOf(ContractError);
    expect(failure).toMatchObject({ at: 'album-page.tracks' });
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
      url: `${API_BASE}/v1/search/events`,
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
