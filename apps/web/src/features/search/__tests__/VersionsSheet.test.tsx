import { portsResolving, renderDetail } from '@features/search/__tests__/detailHarness';
import type { Hit } from '@features/search/core/hit';
import { NO_DETAILS } from '@features/search/core/hit';
import { hitOf, unreleasedHitOf, versionOf } from '@testing/searchFakes';
import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const UNRELEASED_PATH = '/artist/deezer/300/unreleased?q=ada+artist';
const FANS = 5300;
const DURATION_S = 215;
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
    artistType: 'Group',
    area: 'Leeds',
    fanCount: FANS,
    tags: 'rock, indie',
    bio: 'Formed in a garage.\nStill touring.',
  },
});

describe('the versions of an unreleased song', () => {
  it('says where each version can be opened and heard, and its length and date', async () => {
    const withLinks = unreleasedHitOf({
      title: 'Lost Demo',
      versions: [
        versionOf({
          title: 'Demo',
          label: 'Early demo',
          openUrl: 'https://host.example/demo',
          openHost: 'host.example',
          audioLinks: [{ provider: 'youtube', url: 'https://youtube.example/y1' }],
          durationSeconds: DURATION_S,
          releaseDate: '2026-12-24',
        }),
        versionOf({ title: 'Final', openUrl: 'https://host.example/final' }),
      ],
    });
    const user = renderDetail(
      UNRELEASED_PATH,
      portsResolving(ARTIST, {
        detail: {
          artistUnreleased: () => Promise.resolve({ items: [withLinks], pending: false }),
        },
      }),
    );

    await user.click(await screen.findByRole('button', { name: 'Show 2 versions of Lost Demo' }));

    const sheet = screen.getByRole('dialog', { name: 'Lost Demo' });
    expect(within(sheet).getByRole('link', { name: 'Open on host.example' })).toHaveAttribute(
      'href',
      'https://host.example/demo',
    );
    expect(within(sheet).getByRole('link', { name: 'Listen on YouTube' })).toHaveAttribute(
      'href',
      'https://youtube.example/y1',
    );
    expect(within(sheet).getByText('3:35 · 2026-12-24')).toBeVisible();
    expect(within(sheet).getByRole('link', { name: 'Open Final on the web' })).toBeVisible();
  });
});
