import { portsResolving, renderDetail } from '@features/search/__tests__/detailHarness';
import type { Hit } from '@features/search/core/hit';
import type { NewTrack } from '@features/search/core/newTrack';
import type { UnreleasedHit, UnreleasedList } from '@features/search/core/unreleased';
import { expectAccessible } from '@testing/axe';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { OUTSIDE_ARTWORK } from '@testing/outsideArtwork';
import { hitOf, pageOf, recordingPlayback, unreleasedHitOf, versionOf } from '@testing/searchFakes';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { act, fireEvent, screen, within } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

const FAKED_TIMERS: ('setTimeout' | 'clearTimeout' | 'setInterval' | 'clearInterval' | 'Date')[] = [
  'setTimeout',
  'clearTimeout',
  'setInterval',
  'clearInterval',
  'Date',
];
const IN_LIST_DEBOUNCE_MS = 250;
const POLL_MS = 10_000;
const TWO_POLLS_MS = 20_000;
const SPENT_AFTER_MS = 240_000;
const JUST_UNDER_BUDGET_MS = 170_000;
const GENIUS_LINK_NAME = /Open Lost Demo on Genius/;
const SAVE_BUTTON_NAME = /Save Lost Demo/;
const PATH = '/artist/deezer/100/unreleased?q=ada+artist';
const NONE: readonly UnreleasedHit[] = [];
const ARTIST: Hit = hitOf({ kind: 'artist', title: 'Ada Artist', subtitle: null });

function demo(overrides: Partial<UnreleasedHit> = {}): UnreleasedHit {
  return unreleasedHitOf({
    quality: 'Studio',
    versions: [
      versionOf({ title: 'Demo', label: 'Early demo', quality: 'Low' }),
      versionOf({ title: 'Final' }),
    ],
    ...overrides,
  });
}

function listOf(items: readonly UnreleasedHit[], pending = false): UnreleasedList {
  return { items, count: items.length, pending };
}

describe('the unreleased list of an artist', () => {
  it('a11y: the full unreleased list has no axe violations', async () => {
    renderDetail(
      PATH,
      portsResolving(ARTIST, {
        detail: { artistUnreleased: () => Promise.resolve(listOf([demo()])) },
      }),
    );
    await screen.findByText('Lost Demo', OUTSIDE_ARTWORK);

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
    await screen.findByText('Second Idea', OUTSIDE_ARTWORK);
    expect(
      screen
        .getAllByRole('listitem')
        .map((item) => item.querySelector('.sx-unrel-title')?.textContent),
    ).toEqual(['Lost Demo', 'Second Idea']);
    expect(screen.getByText('2 songs')).toBeVisible();
    expect(screen.getByRole('heading', { level: 2, name: 'Lost Demo' })).toBeVisible();
    expect(screen.getByRole('link', { name: 'Back to Ada Artist' })).toHaveAttribute(
      'href',
      expect.stringContaining('/artist/deezer/100'),
    );
  });

  it('asks for every song and names the count the server sent, not the rows it shows', async () => {
    const items = [demo(), demo({ identityKey: 'u-2', title: 'Second Idea', versions: [] })];
    const limits: (number | null)[] = [];
    renderDetail(
      PATH,
      portsResolving(ARTIST, {
        detail: {
          artistUnreleased: (_source, _q, limit) => {
            limits.push(limit);
            return Promise.resolve({ ...listOf(items), count: 41 });
          },
        },
      }),
    );

    await screen.findByText('Second Idea', OUTSIDE_ARTWORK);
    expect(screen.queryByText('41 songs')).not.toBeNull();
    expect(screen.getByText('41 songs')).toBeVisible();
    expect(limits).toEqual([null]);
  });

  describe('searching inside the list asks the server once the typing stops', () => {
    afterEach(() => {
      vi.useRealTimers();
    });

    function renderSearchingInside(answer: (q: string) => Promise<UnreleasedList>): void {
      vi.useFakeTimers({ toFake: FAKED_TIMERS });
      renderDetail(
        PATH,
        portsResolving(ARTIST, {
          detail: { artistUnreleased: (_source, q) => answer(q) },
        }),
      );
    }

    async function typeInList(text: string): Promise<void> {
      await act(() => vi.advanceTimersByTimeAsync(0));
      fireEvent.change(screen.getByLabelText('Search these songs'), { target: { value: text } });
      await act(() => vi.advanceTimersByTimeAsync(IN_LIST_DEBOUNCE_MS));
    }

    it('shows only what the server matched, and says when nothing matches', async () => {
      renderSearchingInside((q) => Promise.resolve(listOf(q === '' ? [demo()] : NONE)));

      await typeInList('zzz');

      expect(screen.getByText('No matches for “zzz”.')).toBeVisible();
      expect(screen.queryByText('Lost Demo', OUTSIDE_ARTWORK)).not.toBeInTheDocument();
    });

    it('says it is searching while the server has not answered', async () => {
      const later = deferred<UnreleasedList>();
      renderSearchingInside((q) => (q === '' ? Promise.resolve(listOf([demo()])) : later.promise));

      await typeInList('zzz');

      expect(screen.getByText('Searching these songs…')).toBeVisible();
      later.resolve(listOf(NONE));
      await act(() => vi.advanceTimersByTimeAsync(0));
      expect(screen.getByText('No matches for “zzz”.')).toBeVisible();
      expect(screen.queryByText('Searching these songs…')).not.toBeInTheDocument();
    });

    it('tidies what is typed before it asks', async () => {
      const tidied = demo({ identityKey: 'u-2', title: 'Tidy Match', versions: [] });
      renderSearchingInside((q) => {
        if (q === '') return Promise.resolve(listOf([demo()]));
        return Promise.resolve(listOf(q === 'lost demo' ? [tidied] : NONE));
      });

      await typeInList('  lost   demo ');

      expect(screen.getByText('Tidy Match', OUTSIDE_ARTWORK)).toBeVisible();
    });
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

    expect(await screen.findByText('No playable songs for this artist.')).toBeVisible();
  });

  it('[artist-unreleased.list.retry] keeps the page and offers a retry when the list cannot be loaded', async () => {
    let attempts = 0;
    const recorded = recordingTelemetry();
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
      recorded.telemetry,
    );

    const alert = await screen.findByRole('alert');
    await user.click(within(alert).getByRole('button', { name: 'Try again' }));

    expect(await screen.findByText('Lost Demo', OUTSIDE_ARTWORK)).toBeVisible();
    expect(performedActions(recorded)).toEqual([{ action: 'artist-unreleased.list.retry' }]);
  });

  it('[artist-unreleased.load.retry] keeps the page and offers a retry when finding the artist fails', async () => {
    let attempts = 0;
    const recorded = recordingTelemetry();
    const user = renderDetail(
      PATH,
      portsResolving(ARTIST, {
        search: {
          search: () => {
            attempts += 1;
            return attempts === 1
              ? Promise.reject(new Error('down'))
              : Promise.resolve(pageOf({ results: [ARTIST] }));
          },
        },
      }),
      recorded.telemetry,
    );

    await user.click(await screen.findByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('heading', { name: 'Not on streaming' })).toBeVisible();
    expect(performedActions(recorded)).toEqual([{ action: 'artist-unreleased.load.retry' }]);
  });

  it('[artist-unreleased.versions.open] [artist-unreleased.versions.close] opens the versions of a track in a sheet and closes it again', async () => {
    const recorded = recordingTelemetry();
    const user = renderDetail(
      PATH,
      portsResolving(ARTIST, {
        detail: { artistUnreleased: () => Promise.resolve(listOf([demo()])) },
      }),
      recorded.telemetry,
    );

    await user.click(await screen.findByRole('button', { name: 'Show 2 versions of Lost Demo' }));

    const sheet = screen.getByRole('dialog', { name: 'Lost Demo' });
    expect(within(sheet).getByText('Early demo')).toBeVisible();
    expect(within(sheet).getByText('Low')).toBeVisible();
    expect(within(sheet).getByText('Final')).toBeVisible();
    await user.click(within(sheet).getByRole('button', { name: 'Close' }));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(performedActions(recorded)).toEqual([
      { action: 'artist-unreleased.versions.open' },
      { action: 'artist-unreleased.versions.close' },
    ]);
  });

  it('saves a track that has audio under the artist, in the UNRELEASED album', async () => {
    const saved: NewTrack[] = [];
    const user = renderDetail(
      PATH,
      portsResolving(ARTIST, {
        detail: {
          artistUnreleased: () =>
            Promise.resolve(
              listOf([
                demo({
                  bestVersionTitle: 'Lost Demo (Final)',
                  audioLinks: [{ provider: 'youtube', externalId: 'abc' }],
                }),
              ]),
            ),
        },
        library: {
          addTrack: (track) => {
            saved.push(track);
            return Promise.resolve({ id: 't-1', status: 'pending' });
          },
        },
      }),
    );

    await user.click(
      await screen.findByRole('button', { name: 'Save Lost Demo (Final) to your library' }),
    );

    expect(saved).toHaveLength(1);
    expect(saved[0]).toMatchObject({
      title: 'Lost Demo (Final)',
      artist: 'Ada Artist',
      album: 'UNRELEASED',
      sources: [{ provider: 'youtube', externalId: 'abc' }],
    });
  });

  it('[artist-unreleased.version.play] plays a track the library already has', async () => {
    const playback = recordingPlayback(null);
    const recorded = recordingTelemetry();
    const user = renderDetail(
      PATH,
      portsResolving(ARTIST, {
        detail: {
          artistUnreleased: () =>
            Promise.resolve(
              listOf([
                demo({
                  audioLinks: [{ provider: 'youtube', externalId: 'abc' }],
                  ownedTrackId: 'owned-9',
                  ownedStatus: 'ready',
                }),
              ]),
            ),
        },
        playback: playback.port,
      }),
      recorded.telemetry,
    );

    await user.click(await screen.findByRole('button', { name: 'Play Lost Demo' }));

    expect(performedActions(recorded)).toEqual([{ action: 'artist-unreleased.version.play' }]);
    expect(playback.requests).toEqual([
      {
        kind: 'library',
        tracks: [
          {
            trackId: 'owned-9',
            title: 'Lost Demo',
            artist: 'Ada Artist',
            artworkUrl: null,
            durationSeconds: null,
          },
        ],
      },
    ]);
  });

  it('opens Genius for a track with no audio and no other link, and says when it has no audio', async () => {
    renderDetail(
      PATH,
      portsResolving(ARTIST, {
        detail: {
          artistUnreleased: () =>
            Promise.resolve(
              listOf([demo({ geniusUrl: 'https://genius.example/lost-demo', hasMedia: false })]),
            ),
        },
      }),
    );

    const link = await screen.findByRole('link', { name: GENIUS_LINK_NAME });

    expect(link).toHaveAttribute('href', 'https://genius.example/lost-demo');
    expect(link).toHaveAttribute('rel', 'noreferrer noopener');
    expect(link).toHaveTextContent('no audio found');
    expect(screen.queryByRole('button', { name: SAVE_BUTTON_NAME })).not.toBeInTheDocument();
  });

  it('says what went wrong and keeps the button when a save fails', async () => {
    const user = renderDetail(
      PATH,
      portsResolving(ARTIST, {
        detail: {
          artistUnreleased: () =>
            Promise.resolve(
              listOf([demo({ audioLinks: [{ provider: 'youtube', externalId: 'abc' }] })]),
            ),
        },
        library: { addTrack: () => Promise.reject(new Error('down')) },
      }),
    );

    await user.click(await screen.findByRole('button', { name: 'Save Lost Demo to your library' }));

    expect(await screen.findByRole('alert')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Save Lost Demo to your library' })).toBeEnabled();
  });

  it('says it is taking longer only once the poll budget is spent', async () => {
    vi.useFakeTimers({
      toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval', 'Date'],
    });
    try {
      renderDetail(
        PATH,
        portsResolving(ARTIST, {
          detail: {
            artistUnreleased: () => Promise.resolve(listOf([demo()], true)),
          },
        }),
      );
      await flushPromises();
      for (let elapsed = 0; elapsed < JUST_UNDER_BUDGET_MS; elapsed += POLL_MS) {
        await act(async () => {
          await vi.advanceTimersByTimeAsync(POLL_MS);
        });
      }

      expect(screen.getByText('Still finding more…')).toBeVisible();
      expect(screen.queryByText('This is taking longer than usual.')).not.toBeInTheDocument();

      for (let elapsed = JUST_UNDER_BUDGET_MS; elapsed < SPENT_AFTER_MS; elapsed += POLL_MS) {
        await act(async () => {
          await vi.advanceTimersByTimeAsync(POLL_MS);
        });
      }

      expect(screen.getByText('This is taking longer than usual.')).toBeVisible();
    } finally {
      vi.useRealTimers();
    }
  });

  it('[artist-unreleased.check-again] starts the polling over when Check again is pressed after the poll budget', async () => {
    vi.useFakeTimers({
      toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval', 'Date'],
    });
    try {
      let asked = 0;
      renderDetail(
        PATH,
        portsResolving(ARTIST, {
          detail: {
            artistUnreleased: () => {
              asked += 1;
              return Promise.resolve(listOf([demo()], true));
            },
          },
        }),
      );
      await flushPromises();
      for (let elapsed = 0; elapsed <= SPENT_AFTER_MS; elapsed += POLL_MS) {
        await act(async () => {
          await vi.advanceTimersByTimeAsync(POLL_MS);
        });
      }
      const check = screen.getByRole('button', { name: 'Check again' });
      const askedBefore = asked;

      await act(async () => {
        check.click();
        await vi.advanceTimersByTimeAsync(TWO_POLLS_MS);
      });

      expect(screen.queryByRole('button', { name: 'Check again' })).not.toBeInTheDocument();
      expect(asked).toBeGreaterThan(askedBefore + 1);
    } finally {
      vi.useRealTimers();
    }
  });

  it('shows no versions button for a track with one version', async () => {
    renderDetail(
      PATH,
      portsResolving(ARTIST, {
        detail: { artistUnreleased: () => Promise.resolve(listOf([demo({ versions: [] })])) },
      }),
    );
    await screen.findByText('Lost Demo', OUTSIDE_ARTWORK);

    expect(
      screen.queryByRole('button', { name: 'Show 1 version of Lost Demo' }),
    ).not.toBeInTheDocument();
  });
});
