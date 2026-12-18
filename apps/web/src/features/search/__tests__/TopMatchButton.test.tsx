import { portsResolving, renderDetail } from '@features/search/__tests__/detailHarness';
import { expectAccessible } from '@testing/axe';
import { hitOf, pageOf } from '@testing/searchFakes';
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const PATH = '/top-match';
const ARTIST = hitOf({
  kind: 'artist',
  title: 'Ada Artist',
  subtitle: null,
  sources: [{ provider: 'deezer', externalId: '100' }],
});

describe('the button that opens the top match for a name', () => {
  it('a11y: the button has no axe violations', async () => {
    renderDetail(PATH, portsResolving(ARTIST));
    await screen.findByRole('button', { name: 'Search for Ada Artist' });

    await expectAccessible();
  });

  it('asks for one artist or track match and opens the top one', async () => {
    const asked: { kinds: readonly string[]; limit: number; q: string }[] = [];
    const user = renderDetail(
      PATH,
      portsResolving(ARTIST, {
        search: {
          search: (request) => {
            asked.push({ kinds: request.kinds, limit: request.limit, q: request.q });
            return Promise.resolve(pageOf({ results: [ARTIST] }));
          },
        },
      }),
    );

    await user.click(screen.getByRole('button', { name: 'Search for Ada Artist' }));

    expect(await screen.findByRole('heading', { name: 'Ada Artist' })).toBeVisible();
    expect(asked[0]).toEqual({ kinds: ['artist', 'track'], limit: 1, q: 'Ada Artist' });
  });

  it('says nothing was found when the search has no match', async () => {
    const user = renderDetail(
      PATH,
      portsResolving(ARTIST, {
        search: { search: () => Promise.resolve(pageOf({ results: [] })) },
      }),
    );

    await user.click(screen.getByRole('button', { name: 'Search for Ada Artist' }));

    expect(await screen.findByText('Nothing found for Ada Artist.')).toBeVisible();
  });

  it('says the search failed and lets the person try again', async () => {
    let attempts = 0;
    const user = renderDetail(
      PATH,
      portsResolving(ARTIST, {
        search: {
          search: () => {
            attempts += 1;
            return attempts === 1
              ? Promise.reject(new Error('down'))
              : Promise.resolve(pageOf({ results: [] }));
          },
        },
      }),
    );

    await user.click(screen.getByRole('button', { name: 'Search for Ada Artist' }));
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't search for Ada Artist.");
    await user.click(screen.getByRole('button', { name: 'Search for Ada Artist' }));

    expect(await screen.findByText('Nothing found for Ada Artist.')).toBeVisible();
  });
});
