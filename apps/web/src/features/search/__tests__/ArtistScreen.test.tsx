import { portsResolving, renderDetail } from '@features/search/__tests__/detailHarness';
import type {
  ArtistPage,
  ArtistSection,
  ArtistSectionKind,
} from '@features/search/core/artistPage';
import type { Hit } from '@features/search/core/hit';
import type { UnreleasedList } from '@features/search/core/unreleased';
import { expectAccessible } from '@testing/axe';
import { OUTSIDE_ARTWORK } from '@testing/outsideArtwork';
import { artistPageOf, hitOf, libraryPageOf, pageOf, unreleasedHitOf } from '@testing/searchFakes';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { screen, waitFor, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const TWO_ITEMS = 2;
const VIEWS = 205716768;
const UNRELEASED_FAILED = /Couldn't load unreleased songs\..*Try again\./;
const PATH = '/artist/deezer/100?q=ada+artist';
const OWNED_TRACKS = 5;
const UNRELEASED_COUNT = 41;
const RAIL_LIMIT = 20;
const ARTIST: Hit = hitOf({
  kind: 'artist',
  title: 'Ada Artist',
  subtitle: null,
  identityKey: 'artist-key-1',
  ownedCount: OWNED_TRACKS,
});
const TOP_TRACK = hitOf({
  title: 'First Light',
  sources: [{ provider: 'deezer', externalId: '11' }],
});
const ALBUM = hitOf({
  kind: 'album',
  title: 'Dawn',
  sources: [{ provider: 'deezer', externalId: '200' }],
});

function release(title: string, id: string): Hit {
  return hitOf({ kind: 'album', title, sources: [{ provider: 'youtube', externalId: id }] });
}

function section(kind: ArtistSectionKind, items: readonly Hit[], partial = false): ArtistSection {
  return { kind, items, partial };
}

function content(
  sections: readonly ArtistSection[] = [
    section('top_songs', [TOP_TRACK]),
    section('albums', [ALBUM]),
  ],
): ArtistPage {
  return artistPageOf({ sections });
}

function unreleased(overrides: Partial<UnreleasedList> = {}): UnreleasedList {
  return { items: [], count: 0, pending: false, ...overrides };
}

describe('the artist page', () => {
  it('a11y: the artist page has no axe violations', async () => {
    renderDetail(
      PATH,
      portsResolving(ARTIST, { detail: { artistPage: () => Promise.resolve(content()) } }),
    );
    await screen.findByRole('link', { name: 'First Light' });

    await expectAccessible();
  });

  it('shows the artist with the library count the server sent', async () => {
    renderDetail(PATH, portsResolving(ARTIST));

    expect(await screen.findByRole('heading', { name: 'Ada Artist' })).toBeVisible();
    expect(screen.getByText('5 in your library')).toBeVisible();
  });

  it('says it cannot find the artist when the search no longer returns it', async () => {
    renderDetail('/artist/deezer/999?q=ada+artist', portsResolving(ARTIST));

    expect(await screen.findByRole('heading', { name: "We couldn't find that" })).toBeVisible();
  });

  it('lists top tracks and albums, and albums link to their own pages', async () => {
    renderDetail(
      PATH,
      portsResolving(ARTIST, { detail: { artistPage: () => Promise.resolve(content()) } }),
    );

    expect(await screen.findByRole('link', { name: 'First Light' })).toHaveAttribute(
      'href',
      expect.stringContaining('/track/deezer/11'),
    );
    expect(screen.getByRole('link', { name: 'Dawn' })).toHaveAttribute(
      'href',
      expect.stringContaining('/album/deezer/200'),
    );
  });

  it('[artist-detail.list.retry] keeps the page and offers a retry when the content cannot be loaded', async () => {
    let attempts = 0;
    const recorded = recordingTelemetry();
    const ports = portsResolving(ARTIST, {
      detail: {
        artistPage: () => {
          attempts += 1;
          return attempts === 1 ? Promise.reject(new Error('down')) : Promise.resolve(content());
        },
      },
    });
    const user = renderDetail(PATH, ports, recorded.telemetry);

    const retries = await screen.findAllByRole('button', { name: 'Try again' });
    await user.click(retries[0] ?? screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('link', { name: 'Dawn' })).toBeVisible();
    expect(performedActions(recorded)).toEqual([{ action: 'artist-detail.list.retry' }]);
  });

  it('[artist-detail.load.retry] keeps the page and offers a retry when finding the artist fails', async () => {
    let attempts = 0;
    const recorded = recordingTelemetry();
    const ports = portsResolving(ARTIST, {
      search: {
        search: () => {
          attempts += 1;
          return attempts === 1
            ? Promise.reject(new Error('down'))
            : Promise.resolve(pageOf({ results: [ARTIST] }));
        },
      },
    });
    const user = renderDetail(PATH, ports, recorded.telemetry);

    await user.click(await screen.findByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('heading', { name: ARTIST.title })).toBeInTheDocument();
    expect(performedActions(recorded)).toEqual([{ action: 'artist-detail.load.retry' }]);
  });

  it('shows each section the server sent under its own title, in the order it sent them', async () => {
    const sections = [
      section('top_songs', [TOP_TRACK]),
      section('albums', [ALBUM]),
      section('eps', [release('Shore EP', 'MPREb_shore')]),
      section('singles', [release('Tide', 'MPREb_tide')]),
      section('live', [release('Live at the Pier', 'MPREb_pier')]),
      section('compilations', [release('Best Of', 'MPREb_best')]),
      section('fans_also_like', [
        hitOf({
          kind: 'artist',
          title: 'Quiet Ferry',
          subtitle: null,
          sources: [{ provider: 'youtube', externalId: 'UCquietFerryChannel00001' }],
        }),
      ]),
    ];
    renderDetail(
      PATH,
      portsResolving(ARTIST, { detail: { artistPage: () => Promise.resolve(content(sections)) } }),
    );
    await screen.findByRole('link', { name: 'Dawn' });

    const titles = [
      'Top songs',
      'Albums',
      'EPs',
      'Singles',
      'Live',
      'Compilations',
      'Fans also like',
    ];
    const headings = screen
      .getAllByRole('heading', { level: 2 })
      .map((heading) => heading.textContent)
      .filter((text) => text !== null && titles.includes(text));
    expect(headings).toEqual(titles);
    expect(
      within(screen.getByRole('region', { name: 'Live' })).getByRole('link', {
        name: 'Live at the Pier',
      }),
    ).toBeVisible();
    expect(
      within(screen.getByRole('region', { name: 'EPs' })).queryByRole('link', { name: 'Tide' }),
    ).toBeNull();
    expect(
      within(screen.getByRole('region', { name: 'Fans also like' })).getByRole('link', {
        name: 'Quiet Ferry',
      }),
    ).toHaveAttribute('href', expect.stringContaining('/artist/youtube/UCquietFerryChannel00001'));
  });

  it('shows the albums the artist appears on after its own releases and before fans also like', async () => {
    const sections = [
      section('albums', [ALBUM]),
      section('appears_on', [
        hitOf({
          kind: 'album',
          title: 'Harder Than Ever',
          subtitle: 'Lil Baby, Ada Artist',
          sources: [{ provider: 'youtube', externalId: 'MPREb_harderEver1' }],
        }),
      ]),
      section('fans_also_like', [
        hitOf({
          kind: 'artist',
          title: 'Quiet Ferry',
          subtitle: null,
          sources: [{ provider: 'youtube', externalId: 'UCquietFerryChannel00001' }],
        }),
      ]),
    ];
    renderDetail(
      PATH,
      portsResolving(ARTIST, { detail: { artistPage: () => Promise.resolve(content(sections)) } }),
    );

    await screen.findByRole('heading', { level: 2, name: 'Albums' });
    const appears = screen.queryByRole('region', { name: 'Appears on' });

    expect(appears).not.toBeNull();
    const titles = ['Albums', 'Appears on', 'Fans also like'];
    const headings = screen
      .getAllByRole('heading', { level: 2 })
      .map((heading) => heading.textContent)
      .filter((text) => text !== null && titles.includes(text));
    expect(headings).toEqual(titles);
    expect(
      appears && within(appears).queryByRole('link', { name: 'Harder Than Ever' }),
    ).toHaveAttribute('href', expect.stringContaining('MPREb_harderEver1'));
  });

  it('says a section the server could not complete may be missing some items', async () => {
    const sections = [
      section('albums', [ALBUM], true),
      section('eps', [release('Shore EP', 'MPREb_shore')]),
    ];
    renderDetail(
      PATH,
      portsResolving(ARTIST, { detail: { artistPage: () => Promise.resolve(content(sections)) } }),
    );

    const albums = await screen.findByRole('region', { name: 'Albums' });
    expect(within(albums).getByRole('note')).toHaveTextContent('Some items may be missing.');
    expect(within(screen.getByRole('region', { name: 'EPs' })).queryByRole('note')).toBeNull();
  });

  it('says no top songs and no albums were found when the server sent no section', async () => {
    renderDetail(
      PATH,
      portsResolving(ARTIST, { detail: { artistPage: () => Promise.resolve(content([])) } }),
    );

    expect(await screen.findByText('No top songs found.')).toBeVisible();
    expect(screen.getByText('No albums found.')).toBeVisible();
  });

  it('shows the artist page audience, area, genres, rating, views and About text', async () => {
    const page = artistPageOf({
      about: {
        imageUrl: 'https://lh3.googleusercontent.com/ada',
        description: 'Ada Artist is a band from a harbour town.',
        audience: '1.77M monthly audience',
        views: VIEWS,
        area: 'Canada',
        genres: ['surf rock', 'psychedelic'],
        rating: { value: 4.5, votes: 3 },
      },
    });
    renderDetail(
      PATH,
      portsResolving(ARTIST, { detail: { artistPage: () => Promise.resolve(page) } }),
    );

    expect(await screen.findByText('1.77M monthly audience')).toBeVisible();
    expect(screen.getByText('Canada')).toBeVisible();
    expect(screen.getByText('surf rock, psychedelic')).toBeVisible();
    expect(screen.getByText(new Intl.NumberFormat().format(VIEWS))).toBeVisible();
    expect(screen.getByText('Ada Artist is a band from a harbour town.')).toBeVisible();
  });

  it('lists the library tracks asked for with the identity key of the artist', async () => {
    const asked: unknown[] = [];
    const ports = portsResolving(ARTIST, {
      detail: {
        libraryTracks: (filter) => {
          asked.push(filter);
          return Promise.resolve(
            libraryPageOf({
              total: 1,
              items: [
                {
                  id: 'lib-1',
                  title: 'First Light',
                  artist: 'Ada Artist',
                  album: null,
                  durationSeconds: null,
                  status: 'failed',
                },
              ],
            }),
          );
        },
      },
    });
    renderDetail(PATH, ports);

    expect(await screen.findByText('1 song in your library')).toBeVisible();
    expect(screen.getByText('Download failed')).toBeVisible();
    expect(asked).toEqual([{ by: 'artist', identityKey: 'artist-key-1' }]);
  });

  it('asks for no library tracks when the server sent no identity key', async () => {
    const asked: unknown[] = [];
    const ports = portsResolving(hitOf({ ...ARTIST, identityKey: null }), {
      detail: {
        libraryTracks: (filter) => {
          asked.push(filter);
          return Promise.resolve(libraryPageOf());
        },
      },
    });
    renderDetail(PATH, ports);

    await screen.findByRole('heading', { name: 'Ada Artist' });

    expect(screen.queryByRole('heading', { name: 'In your library' })).not.toBeInTheDocument();
    expect(asked).toEqual([]);
  });

  it('[artist-detail.unreleased.open] lists unreleased tracks with a safe external link and a link to all of them', async () => {
    const limits: (number | null)[] = [];
    const ports = portsResolving(ARTIST, {
      detail: {
        artistUnreleased: (_source, _q, limit) => {
          limits.push(limit);
          return Promise.resolve(
            unreleased({
              count: UNRELEASED_COUNT,
              items: [
                unreleasedHitOf({
                  releaseDate: '2027-01-01',
                  openUrl: 'https://genius.example.com/lost-demo',
                  openHost: 'genius.example.com',
                  offStreaming: true,
                }),
              ],
            }),
          );
        },
      },
    });
    renderDetail(PATH, ports);

    expect(await screen.findByRole('heading', { name: 'Unreleased' })).toBeVisible();
    expect(screen.getByText('Lost Demo', OUTSIDE_ARTWORK)).toBeVisible();
    const link = screen.getByRole('link', { name: 'Open Lost Demo on genius.example.com' });
    expect(link).toHaveAttribute('rel', 'noreferrer noopener');
    expect(link).toHaveAttribute('target', '_blank');
    expect(screen.queryByRole('link', { name: 'See all (41)' })).not.toBeNull();
    expect(screen.getByRole('link', { name: 'See all (41)' })).toHaveAttribute(
      'href',
      expect.stringContaining('/unreleased'),
    );
    expect(limits).toEqual([RAIL_LIMIT]);
  });

  it('says quietly that unreleased tracks could not load, and loads them again on retry', async () => {
    const answers = [
      () => Promise.reject(new Error('down')),
      () => Promise.resolve(unreleased({ items: [unreleasedHitOf()] })),
    ];
    const asked = { count: 0 };
    const ports = portsResolving(ARTIST, {
      detail: {
        artistUnreleased: () => {
          const answer = answers[Math.min(asked.count, answers.length - 1)];
          asked.count += 1;
          return answer === undefined ? Promise.reject(new Error('none')) : answer();
        },
      },
    });
    const user = renderDetail(PATH, ports);

    expect(await screen.findByText(UNRELEASED_FAILED)).toBeVisible();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Ada Artist' })).toBeVisible();

    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByText('Lost Demo', OUTSIDE_ARTWORK)).toBeVisible();
  });

  it('says it is still finding more while it shows the unreleased tracks it has', async () => {
    const ports = portsResolving(ARTIST, {
      detail: {
        artistUnreleased: () =>
          Promise.resolve(unreleased({ items: [unreleasedHitOf()], pending: true })),
      },
    });
    renderDetail(PATH, ports);

    expect(await screen.findByText('Lost Demo', OUTSIDE_ARTWORK)).toBeVisible();
    expect(screen.getByText('Still finding more…')).toBeVisible();
  });

  it('says it is still checking when unreleased tracks are pending', async () => {
    const ports = portsResolving(ARTIST, {
      detail: { artistUnreleased: () => Promise.resolve(unreleased({ pending: true })) },
    });
    renderDetail(PATH, ports);

    expect(
      await screen.findByText('Still checking for unreleased songs. Check back in a moment.'),
    ).toBeVisible();
  });
});

describe('the events the artist page sends', () => {
  it('reports the artist content it shows', async () => {
    const { telemetry, events } = recordingTelemetry();
    renderDetail(
      PATH,
      portsResolving(ARTIST, { detail: { artistPage: () => Promise.resolve(content()) } }),
      telemetry,
    );

    await screen.findByRole('link', { name: 'Dawn' });

    await waitFor(() => {
      expect(events.find((event) => event.type === 'detail_settled')).toMatchObject({
        payload: { content_status: 'ok', content_kind: 'artist_content', shown_count: TWO_ITEMS },
      });
    });
  });
});
