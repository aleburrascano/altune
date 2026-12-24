import { portsResolving, renderDetail } from '@features/search/__tests__/detailHarness';
import type { Hit } from '@features/search/core/hit';
import { NO_DETAILS } from '@features/search/core/hit';
import { expectAccessible } from '@testing/axe';
import { artistPageOf, hitOf, releaseFactsOf } from '@testing/searchFakes';
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const ARTIST_PATH = '/artist/deezer/300?q=ada+artist';
const TRACK_PATH = '/track/deezer/100?q=first+light';
const VIEWS = 5300;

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
