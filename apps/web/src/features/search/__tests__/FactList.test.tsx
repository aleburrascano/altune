import { portsResolving, renderDetail } from '@features/search/__tests__/detailHarness';
import type { Hit } from '@features/search/core/hit';
import { NO_DETAILS } from '@features/search/core/hit';
import { expectAccessible } from '@testing/axe';
import { artistPageOf, creditsOf, hitListOf, hitOf, releaseFactsOf } from '@testing/searchFakes';
import { screen, waitFor, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const ALBUM_PATH = '/album/deezer/100?q=dawn+ada+artist';
const ARTIST_PATH = '/artist/deezer/300?q=ada+artist';
const TRACK_PATH = '/track/deezer/100?q=first+light';
const VOTES = 120;
const RATING = 4.25;
const VIEWS = 5300;
const DISC_TWO = 2;
const ORIGINAL_YEAR = 2019;
const VOTE_WORD = /vote/;
const DISC_TITLE = /^Disc/;
const SOURCE_LINK = { provider: 'deezer', url: 'https://deezer.example/album/100' };

const ALBUM: Hit = hitOf({
  kind: 'album',
  title: 'Dawn',
  subtitle: 'Ada Artist',
  identityKey: 'album-key-1',
  links: [SOURCE_LINK],
  details: {
    ...NO_DETAILS,
    releaseDate: '2019-05-03',
    copyright: '(c) 2019 Example Records',
    secondaryTypes: 'live',
  },
});
const ARTIST: Hit = hitOf({
  kind: 'artist',
  title: 'Ada Artist',
  subtitle: null,
  sources: [{ provider: 'deezer', externalId: '300' }],
  collapsedArtists: 2,
  inLibrary: true,
  links: [{ provider: 'itunes', url: 'https://itunes.example/ada' }],
  details: {
    ...NO_DETAILS,
    disambiguation: 'the band from Leeds',
  },
});

function aboutPage(description: string) {
  return {
    detail: {
      artistPage: () =>
        Promise.resolve(
          artistPageOf({
            about: {
              ...artistPageOf().about,
              description,
              area: 'Leeds',
              genres: ['rock', 'indie'],
              views: VIEWS,
            },
          }),
        ),
    },
  };
}

function onDisc(title: string, disc: number): Hit {
  return hitOf({
    title,
    sources: [{ provider: 'deezer', externalId: title }],
    details: { ...NO_DETAILS, discNumber: disc },
  });
}

describe('the album page shows what the server sent about the album', () => {
  it('a11y: the album page with every detail has no axe violations', async () => {
    renderDetail(
      ALBUM_PATH,
      portsResolving(ALBUM, {
        detail: {
          releaseFacts: () => Promise.resolve(releaseFactsOf({ genres: ['rock'] })),
          credits: () => Promise.resolve(creditsOf({ explicit: true, label: 'Example Records' })),
        },
      }),
    );
    await screen.findByText('Example Records');

    await expectAccessible();
  });

  it('shows the full release date, the label, the genres, the kind, the rating and the copyright', async () => {
    renderDetail(
      ALBUM_PATH,
      portsResolving(ALBUM, {
        detail: {
          releaseFacts: () =>
            Promise.resolve(
              releaseFactsOf({
                year: 2019,
                genres: ['rock', 'indie'],
                rating: RATING,
                ratingVotes: VOTES,
                primaryType: 'Album',
                secondaryTypes: ['Live', 'Remix'],
              }),
            ),
          credits: () => Promise.resolve(creditsOf({ label: 'Example Records', genres: ['pop'] })),
        },
      }),
    );

    expect(await screen.findByText('Example Records')).toBeVisible();
    expect(screen.getByText('2019-05-03')).toBeVisible();
    expect(screen.getByText('rock, indie')).toBeVisible();
    expect(screen.getByText('Album · Live, Remix')).toBeVisible();
    expect(screen.getByText('4.3 of 5, 120 votes')).toBeVisible();
    expect(screen.getByText('(c) 2019 Example Records')).toBeVisible();
    expect(screen.queryByText('Released 2019')).not.toBeInTheDocument();
  });

  it('keeps the original year when the release date shown is a reissue from another year', async () => {
    const reissue: Hit = { ...ALBUM, details: { ...ALBUM.details, releaseDate: '2021-03-01' } };
    renderDetail(
      ALBUM_PATH,
      portsResolving(reissue, {
        detail: { releaseFacts: () => Promise.resolve(releaseFactsOf({ year: ORIGINAL_YEAR })) },
      }),
    );

    expect(await screen.findByText('Released 2019')).toBeVisible();
    expect(screen.getByText('2021-03-01')).toBeVisible();
  });

  it('shows the rating without a vote count when nobody has voted', async () => {
    renderDetail(
      ALBUM_PATH,
      portsResolving(ALBUM, {
        detail: {
          releaseFacts: () => Promise.resolve(releaseFactsOf({ rating: RATING, ratingVotes: 0 })),
        },
      }),
    );

    expect(await screen.findByText('4.3 of 5')).toBeVisible();
    expect(screen.queryByText(VOTE_WORD)).not.toBeInTheDocument();
  });

  it('falls back to the Deezer genres, then to the tags, and to the kind the result carried', async () => {
    const tagged: Hit = { ...ALBUM, details: { ...ALBUM.details, tags: 'shoegaze' } };
    renderDetail(ALBUM_PATH, portsResolving(tagged));

    expect(await screen.findByText('shoegaze')).toBeVisible();
    expect(screen.getByText('live')).toBeVisible();
  });

  it('marks the album explicit when the server says so', async () => {
    renderDetail(
      ALBUM_PATH,
      portsResolving(ALBUM, {
        detail: { credits: () => Promise.resolve(creditsOf({ explicit: true })) },
      }),
    );

    expect(await screen.findByText('Explicit')).toBeVisible();
  });

  it('shows no explicit mark when the server did not send one', async () => {
    renderDetail(ALBUM_PATH, portsResolving(ALBUM));

    await screen.findByRole('heading', { name: 'Dawn' });
    expect(screen.queryByText('Explicit')).not.toBeInTheDocument();
  });

  it('uses the enrichment artwork when the result had none', async () => {
    renderDetail(
      ALBUM_PATH,
      portsResolving(ALBUM, {
        detail: {
          releaseFacts: () =>
            Promise.resolve(releaseFactsOf({ artworkUrl: 'https://art.example/dawn.jpg' })),
        },
      }),
    );

    await waitFor(() => {
      expect(document.querySelector('img')).toHaveAttribute('src', 'https://art.example/dawn.jpg');
    });
  });

  it('keeps the result artwork when it has one', async () => {
    renderDetail(
      ALBUM_PATH,
      portsResolving(
        { ...ALBUM, imageUrl: 'https://art.example/own.jpg' },
        {
          detail: {
            releaseFacts: () =>
              Promise.resolve(releaseFactsOf({ artworkUrl: 'https://art.example/other.jpg' })),
          },
        },
      ),
    );

    await screen.findByRole('heading', { name: 'Dawn' });
    expect(document.querySelector('img')).toHaveAttribute('src', 'https://art.example/own.jpg');
  });

  it('says quietly that some details could not be loaded when an enrichment is degraded', async () => {
    renderDetail(
      ALBUM_PATH,
      portsResolving(ALBUM, {
        detail: { credits: () => Promise.resolve(creditsOf({ degraded: true })) },
      }),
    );

    expect(await screen.findByText('Some details could not be loaded right now.')).toBeVisible();
  });

  it('says nothing about missing details when none are degraded', async () => {
    renderDetail(ALBUM_PATH, portsResolving(ALBUM));

    await screen.findByRole('heading', { name: 'Dawn' });
    expect(screen.queryByText('Some details could not be loaded right now.')).toBeNull();
  });

  it('opens the album in its source from a link that leaves the app', async () => {
    renderDetail(ALBUM_PATH, portsResolving(ALBUM));

    const link = await screen.findByRole('link', { name: 'Open in Deezer' });
    expect(link).toHaveAttribute('href', SOURCE_LINK.url);
    expect(link).toHaveAttribute('target', '_blank');
    expect(link).toHaveAttribute('rel', expect.stringContaining('noopener'));
  });

  it('groups the track list by disc, in the order the server sent', async () => {
    renderDetail(
      ALBUM_PATH,
      portsResolving(ALBUM, {
        detail: {
          albumTracks: () =>
            Promise.resolve(
              hitListOf([onDisc('Opening', 1), onDisc('Middle', 1), onDisc('Reprise', DISC_TWO)]),
            ),
        },
      }),
    );

    const first = await screen.findByRole('region', { name: 'Disc 1' });
    const second = screen.getByRole('region', { name: 'Disc 2' });
    expect(
      within(first)
        .getAllByRole('link')
        .map((link) => link.textContent),
    ).toEqual(['Opening', 'Middle']);
    expect(within(second).getByRole('link', { name: 'Reprise' })).toBeVisible();
  });

  it('keeps every group when the server repeats a disc number later in the list', async () => {
    renderDetail(
      ALBUM_PATH,
      portsResolving(ALBUM, {
        detail: {
          albumTracks: () =>
            Promise.resolve(
              hitListOf([onDisc('Opening', 1), onDisc('Middle', DISC_TWO), onDisc('Again', 1)]),
            ),
        },
      }),
    );

    await screen.findByRole('link', { name: 'Again' });
    expect(screen.getAllByRole('region', { name: 'Disc 1' })).toHaveLength(DISC_TWO);
  });

  it('says where the songs came from once, after every disc', async () => {
    renderDetail(
      ALBUM_PATH,
      portsResolving(ALBUM, {
        detail: {
          albumTracks: () =>
            Promise.resolve(
              hitListOf([onDisc('Opening', 1), onDisc('Reprise', DISC_TWO)], {
                provider: 'deezer',
                partial: true,
              }),
            ),
        },
      }),
    );

    const caption = await screen.findByText('From Deezer');
    expect(screen.getAllByText('From Deezer')).toHaveLength(1);
    expect(screen.getAllByText('Some items may be missing.')).toHaveLength(1);
    for (const disc of screen.getAllByRole('region', { name: DISC_TITLE })) {
      expect(within(disc).queryByText('From Deezer')).not.toBeInTheDocument();
      expect(disc.compareDocumentPosition(caption) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    }
  });

  it('keeps one list when the tracks carry no disc or only one', async () => {
    renderDetail(
      ALBUM_PATH,
      portsResolving(ALBUM, {
        detail: {
          albumTracks: () => Promise.resolve(hitListOf([hitOf({ title: 'Opening' })])),
        },
      }),
    );

    await screen.findByRole('link', { name: 'Opening' });
    expect(screen.queryByRole('region', { name: 'Disc 1' })).not.toBeInTheDocument();
    expect(screen.getByRole('region', { name: 'Songs' })).toBeVisible();
  });
});

describe('the artist page shows what the server sent about the artist', () => {
  it('a11y: the artist page with its details has no axe violations', async () => {
    renderDetail(ARTIST_PATH, portsResolving(ARTIST, aboutPage('Formed in a garage.')));
    await screen.findByText('Formed in a garage.', { exact: false });

    await expectAccessible();
  });

  it('shows the area, the genres, the views and the About text of the artist page', async () => {
    renderDetail(
      ARTIST_PATH,
      portsResolving(ARTIST, aboutPage('Formed in a garage.\nStill touring.')),
    );

    expect(await screen.findByText('Leeds')).toBeVisible();
    expect(screen.getByText('5,300')).toBeVisible();
    expect(screen.getByText('rock, indie')).toBeVisible();
    expect(screen.getByRole('heading', { name: 'About' })).toBeVisible();
    expect(screen.getByText('Formed in a garage.', { exact: false })).toBeVisible();
  });

  it('tells this artist from another with the same name, and says how many were folded in', async () => {
    renderDetail(ARTIST_PATH, portsResolving(ARTIST));

    expect(await screen.findByText('Artist · the band from Leeds')).toBeVisible();
    expect(screen.getByText('and 2 more with this name')).toBeVisible();
    expect(
      screen.getAllByText('In your library').some((mark) => mark.classList.contains('pill')),
    ).toBe(true);
  });

  it('renders the About text as text, never as markup', async () => {
    renderDetail(
      ARTIST_PATH,
      portsResolving(ARTIST, aboutPage('<img src=x onerror=alert(1)> loud')),
    );

    expect(await screen.findByText('<img src=x onerror=alert(1)> loud')).toBeVisible();
  });

  it('shows no biography section or facts when the server sent none', async () => {
    renderDetail(
      ARTIST_PATH,
      portsResolving(
        hitOf({
          kind: 'artist',
          title: 'Ada Artist',
          sources: [{ provider: 'deezer', externalId: '300' }],
        }),
      ),
    );

    await screen.findByRole('heading', { name: 'Ada Artist' });
    expect(screen.queryByRole('heading', { name: 'About' })).not.toBeInTheDocument();
    expect(screen.queryByText('Views')).not.toBeInTheDocument();
  });

  it('opens the artist in its source', async () => {
    renderDetail(ARTIST_PATH, portsResolving(ARTIST));

    expect(await screen.findByRole('link', { name: 'Open in iTunes' })).toHaveAttribute(
      'href',
      'https://itunes.example/ada',
    );
  });
});

describe('the song page shows what the server sent about the song', () => {
  it('shows the composer under its label', async () => {
    renderDetail(
      TRACK_PATH,
      portsResolving(hitOf({ details: { ...NO_DETAILS, composer: 'Cy Composer' } })),
    );

    expect(await screen.findByText('Cy Composer')).toBeVisible();
    expect(screen.getByText('Composer')).toBeVisible();
  });

  it('says quietly that some details could not be loaded when the MusicBrainz lookup is degraded', async () => {
    renderDetail(
      TRACK_PATH,
      portsResolving(hitOf(), {
        detail: { releaseFacts: () => Promise.resolve(releaseFactsOf({ degraded: true })) },
      }),
    );

    expect(await screen.findByText('Some details could not be loaded right now.')).toBeVisible();
  });

  it('words a guest by the role the server gave and lists one with a role it does not know plainly', async () => {
    renderDetail(
      TRACK_PATH,
      portsResolving(
        hitOf({
          featuredArtists: [
            { name: 'Bo', role: 'featured' },
            { name: 'Cy', role: 'unknown' },
          ],
        }),
      ),
    );

    expect(await screen.findByText('Song · Ada Artist feat. Bo, Cy')).toBeVisible();
  });
});
