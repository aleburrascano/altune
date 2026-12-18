import { portsResolving, renderDetail } from '@features/search/__tests__/detailHarness';
import type { Hit } from '@features/search/core/hit';
import { NO_DETAILS } from '@features/search/core/hit';
import { hitListOf, hitOf } from '@testing/searchFakes';
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const ALBUM_PATH = '/album/deezer/100?q=dawn+ada+artist';
const TRACK_PATH = '/track/deezer/100?q=first+light';
const FROM_LINE = /^From /;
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

describe('a list says where it came from and why it is not whole', () => {
  it('names the source that answered and notes an incomplete list', async () => {
    renderDetail(
      ALBUM_PATH,
      portsResolving(ALBUM, {
        detail: {
          albumTracks: () =>
            Promise.resolve(
              hitListOf([hitOf({ title: 'Opening' })], { provider: 'deezer', partial: true }),
            ),
        },
      }),
    );

    expect(await screen.findByText('From Deezer')).toBeVisible();
    expect(screen.getByText('Some items may be missing.')).toBeVisible();
  });

  it('says nothing about the source of a complete list that did not name one', async () => {
    renderDetail(
      ALBUM_PATH,
      portsResolving(ALBUM, {
        detail: {
          albumTracks: () => Promise.resolve(hitListOf([hitOf({ title: 'Opening' })])),
        },
      }),
    );

    await screen.findByRole('link', { name: 'Opening' });
    expect(screen.queryByText(FROM_LINE)).not.toBeInTheDocument();
    expect(screen.queryByText('Some items may be missing.')).not.toBeInTheDocument();
  });

  it.each([
    ['timeout', 'failed', 'The source took too long to answer. Try again.'],
    ['rate_limited', 'failed', 'The source is busy right now. Try again in a moment.'],
    ['circuit_open', 'failed', 'The source is paused after repeated errors. Try again later.'],
    ['unserved', 'ok', 'This source has nothing for this one.'],
  ] as const)('says why a source served nothing: %s', async (failure, outcome, text) => {
    renderDetail(
      TRACK_PATH,
      portsResolving(hitOf(), {
        detail: { relatedTracks: () => Promise.resolve(hitListOf([], { failure, outcome })) },
      }),
    );

    expect(await screen.findByText(text)).toBeVisible();
  });

  it('words a failed source with no reason the old way', async () => {
    renderDetail(
      TRACK_PATH,
      portsResolving(hitOf(), {
        detail: {
          relatedTracks: () => Promise.resolve(hitListOf([], { outcome: 'failed' })),
        },
      }),
    );

    expect(
      await screen.findByText("Couldn't load this from its source right now. Try again."),
    ).toBeVisible();
  });
});
