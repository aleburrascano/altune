import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { Hit, UnreleasedHit, UnreleasedList } from '@features/search';
import { expectAccessible } from '@testing/axe';
import { hitOf } from '@testing/searchFakes';
import { portsResolving, renderDetail } from '@features/search/__tests__/detailHarness';

const PATH = '/artist/deezer/100/unreleased?q=ada+artist';
const NONE: readonly UnreleasedHit[] = [];
const ARTIST: Hit = hitOf({ kind: 'artist', title: 'Ada Artist', subtitle: null });

function demo(overrides: Partial<UnreleasedHit> = {}): UnreleasedHit {
  return {
    identityKey: 'u-1',
    title: 'Lost Demo',
    artistName: null,
    coverUrl: null,
    releaseDate: null,
    quality: 'Studio',
    versions: [
      { title: 'Demo', label: 'Early demo', quality: 'Low' },
      { title: 'Final', label: null, quality: null },
    ],
    openUrl: null,
    openHost: null,
    offStreaming: false,
    ...overrides,
  };
}

function listOf(items: readonly UnreleasedHit[], pending = false): UnreleasedList {
  return { items, pending };
}

describe('UnreleasedScreen', () => {
  it('a11y: the full unreleased list has no axe violations', async () => {
    renderDetail(
      PATH,
      portsResolving(ARTIST, {
        detail: { artistUnreleased: () => Promise.resolve(listOf([demo()])) },
      }),
    );
    await screen.findByText('Lost Demo');

    await expectAccessible();
  });

  it('lists every track the server sent, in its order, and links back to the artist', async () => {
    const items = [demo(), demo({ identityKey: 'u-2', title: 'Second Idea', versions: [] })];
    renderDetail(
      PATH,
      portsResolving(ARTIST, {
        detail: { artistUnreleased: () => Promise.resolve(listOf(items)) },
      }),
    );

    expect(await screen.findByRole('heading', { name: 'Not on streaming' })).toBeVisible();
    await screen.findByText('Second Idea');
    expect(
      screen
        .getAllByRole('listitem')
        .map((item) => item.querySelector('.result-title')?.textContent),
    ).toEqual(['Lost Demo', 'Second Idea']);
    expect(screen.getByText('2 tracks')).toBeVisible();
    expect(screen.getByRole('link', { name: 'Back to Ada Artist' })).toHaveAttribute(
      'href',
      expect.stringContaining('/artist/deezer/100'),
    );
  });

  it('asks the server to search inside the list and says when nothing matches', async () => {
    const asked: string[] = [];
    const user = renderDetail(
      PATH,
      portsResolving(ARTIST, {
        detail: {
          artistUnreleased: (_source, _name, q) => {
            asked.push(q);
            return Promise.resolve(listOf(q === '' ? [demo()] : NONE));
          },
        },
      }),
    );
    await screen.findByText('Lost Demo');

    await user.type(screen.getByLabelText('Search these tracks'), 'zzz');

    expect(await screen.findByText('No matches for “zzz”.')).toBeVisible();
    expect(asked).toEqual(['', 'zzz']);
  });

  it('says it is still finding more while the server is pending', async () => {
    renderDetail(
      PATH,
      portsResolving(ARTIST, {
        detail: { artistUnreleased: () => Promise.resolve(listOf([demo()], true)) },
      }),
    );

    expect(await screen.findByText('Still finding more…')).toBeVisible();
  });

  it('says there is nothing to show when the artist has no tracks', async () => {
    renderDetail(PATH, portsResolving(ARTIST));

    expect(await screen.findByText('No playable tracks for this artist.')).toBeVisible();
  });

  it('keeps the page and offers a retry when the list cannot be loaded', async () => {
    let attempts = 0;
    const user = renderDetail(
      PATH,
      portsResolving(ARTIST, {
        detail: {
          artistUnreleased: () => {
            attempts += 1;
            return attempts === 1
              ? Promise.reject(new Error('down'))
              : Promise.resolve(listOf([demo()]));
          },
        },
      }),
    );

    const alert = await screen.findByRole('alert');
    await user.click(within(alert).getByRole('button', { name: 'Try again' }));

    expect(await screen.findByText('Lost Demo')).toBeVisible();
  });

  it('opens the versions of a track in a sheet and closes it again', async () => {
    const user = renderDetail(
      PATH,
      portsResolving(ARTIST, {
        detail: { artistUnreleased: () => Promise.resolve(listOf([demo()])) },
      }),
    );

    await user.click(await screen.findByRole('button', { name: 'Show 2 versions of Lost Demo' }));

    const sheet = screen.getByRole('dialog', { name: 'Lost Demo' });
    expect(within(sheet).getByText('Early demo')).toBeVisible();
    expect(within(sheet).getByText('Low')).toBeVisible();
    expect(within(sheet).getByText('Final')).toBeVisible();
    await user.click(within(sheet).getByRole('button', { name: 'Close' }));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('shows no versions button for a track with one version', async () => {
    renderDetail(
      PATH,
      portsResolving(ARTIST, {
        detail: { artistUnreleased: () => Promise.resolve(listOf([demo({ versions: [] })])) },
      }),
    );
    await screen.findByText('Lost Demo');

    expect(
      screen.queryByRole('button', { name: 'Show 1 version of Lost Demo' }),
    ).not.toBeInTheDocument();
  });
});
