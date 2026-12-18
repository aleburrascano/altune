import { portsResolving, renderDetail } from '@features/search/__tests__/detailHarness';
import type { Hit } from '@features/search/core/hit';
import type { ArtistContent } from '@features/search/core/listView';
import type { UnreleasedList } from '@features/search/core/unreleased';
import { expectAccessible } from '@testing/axe';
import { OUTSIDE_ARTWORK } from '@testing/outsideArtwork';
import { hitListOf, hitOf, libraryPageOf, pageOf, unreleasedHitOf } from '@testing/searchFakes';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const TWO_ITEMS = 2;
const UNRELEASED_FAILED = /Couldn't load unreleased songs\..*Try again\./;
const PATH = '/artist/deezer/100?q=ada+artist';
const OWNED_TRACKS = 5;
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

function content(overrides: Partial<ArtistContent> = {}): ArtistContent {
  return { topTracks: hitListOf([TOP_TRACK]), albums: hitListOf([ALBUM]), ...overrides };
}

function unreleased(overrides: Partial<UnreleasedList> = {}): UnreleasedList {
  return { items: [], pending: false, ...overrides };
}

describe('the artist page', () => {
  it('a11y: the artist page has no axe violations', async () => {
    renderDetail(
      PATH,
      portsResolving(ARTIST, { detail: { artistContent: () => Promise.resolve(content()) } }),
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
      portsResolving(ARTIST, { detail: { artistContent: () => Promise.resolve(content()) } }),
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
        artistContent: () => {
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

  it('says albums are still loading while top tracks are shown', async () => {
    const ports = portsResolving(ARTIST, {
      detail: {
        artistContent: () =>
          Promise.resolve(content({ albums: hitListOf([], { outcome: 'pending' }) })),
      },
    });
    renderDetail(PATH, ports);

    expect(await screen.findByText('Still loading, check back in a moment.')).toBeVisible();
    expect(screen.getByRole('link', { name: 'First Light' })).toBeVisible();
  });

  it('says albums could not be loaded from their source', async () => {
    const ports = portsResolving(ARTIST, {
      detail: {
        artistContent: () =>
          Promise.resolve(content({ albums: hitListOf([], { outcome: 'failed' }) })),
      },
    });
    renderDetail(PATH, ports);

    expect(
      await screen.findByText("Couldn't load this from its source right now. Try again."),
    ).toBeVisible();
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
    const ports = portsResolving(ARTIST, {
      detail: {
        artistUnreleased: () =>
          Promise.resolve(
            unreleased({
              items: [
                unreleasedHitOf({
                  releaseDate: '2027-01-01',
                  openUrl: 'https://genius.example.com/lost-demo',
                  openHost: 'genius.example.com',
                  offStreaming: true,
                }),
              ],
            }),
          ),
      },
    });
    renderDetail(PATH, ports);

    expect(await screen.findByRole('heading', { name: 'Unreleased' })).toBeVisible();
    expect(screen.getByText('Lost Demo', OUTSIDE_ARTWORK)).toBeVisible();
    const link = screen.getByRole('link', { name: 'Open Lost Demo on genius.example.com' });
    expect(link).toHaveAttribute('rel', 'noreferrer noopener');
    expect(link).toHaveAttribute('target', '_blank');
    expect(screen.getByRole('link', { name: 'See all (1)' })).toHaveAttribute(
      'href',
      expect.stringContaining('/unreleased'),
    );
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
    const content: ArtistContent = {
      topTracks: hitListOf([TOP_TRACK]),
      albums: hitListOf([ALBUM]),
    };
    renderDetail(
      PATH,
      portsResolving(ARTIST, { detail: { artistContent: () => Promise.resolve(content) } }),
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
