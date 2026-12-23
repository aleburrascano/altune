import { portsWith, renderSearch, scriptedSearch } from '@features/search/__tests__/searchHarness';
import type { FavoriteEntry } from '@features/search/core/favorites';
import type { Hit } from '@features/search/core/hit';
import type { SavedTrack } from '@features/search/core/owned';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { OUTSIDE_ARTWORK } from '@testing/outsideArtwork';
import {
  fakeVisibility,
  hitOf,
  pageOf,
  recordingPlayback,
  unreleasedHitOf,
  versionOf,
} from '@testing/searchFakes';
import { performedActions, recordingTelemetry, typesOf } from '@testing/telemetryFakes';
import { act, screen, waitFor, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const UNRELEASED_FAILED = /Couldn't load unreleased songs\..*Try again\./;
const HALF = 0.5;
const MORE = hitOf({
  title: 'Second Wind',
  favoriteKey: 'fav-2',
  sources: [{ provider: 'deezer', externalId: '101' }],
});
const PATH = '/search?q=first+light';
const SEARCH_FAILED = "Couldn't search.";
const FIRST_PAGE_SIZE = 3;
const NO_MATCHES = /No matches for/;
const SHOWING_FOR = /Showing results for/;
const SEARCH_INSTEAD = /Search instead for/;
const LOAD_MORE = /Load more/;
const SEE_ALL = /See all/;
const TRACK = hitOf();
const ALBUM = hitOf({
  kind: 'album',
  title: 'Dawn',
  subtitle: 'Ada Artist',
  favoriteKey: 'fav-album',
  sources: [{ provider: 'deezer', externalId: '200' }],
  ownedCount: 3,
  trackCount: 10,
});
const ARTIST = hitOf({
  kind: 'artist',
  title: 'Ada Artist',
  subtitle: null,
  favoriteKey: 'fav-artist',
  sources: [{ provider: 'deezer', externalId: '300' }],
});
const UNKNOWN = hitOf({ kind: 'other', title: 'Mystery Item', favoriteKey: 'fav-other' });

function fullPage() {
  return pageOf({
    results: [TRACK, ALBUM, ARTIST],
    topResult: ARTIST,
    sections: [
      { kind: 'track', hasMore: true, items: [TRACK] },
      { kind: 'album', hasMore: false, items: [ALBUM] },
    ],
  });
}

function firstPage() {
  return pageOf({
    searchId: 'search-1',
    results: [TRACK],
    sections: [{ kind: 'track', hasMore: true, items: [TRACK] }],
    hasMore: true,
  });
}

function onePage(hit: Hit) {
  return pageOf({ results: [hit], sections: [{ kind: 'track', hasMore: false, items: [hit] }] });
}

function loadsOnce<Reply>(reply: Reply): () => Promise<Reply> {
  const replies = [Promise.resolve(reply)];
  return () => replies.shift() ?? deferred<Reply>().promise;
}

function rowOf(title: string): HTMLElement {
  const link = screen.queryByRole('link', { name: title });
  const row = (link ?? screen.getByText(title, OUTSIDE_ARTWORK)).closest('li');
  if (row === null) throw new Error(`no row for ${title}`);
  return row;
}

describe('the results', () => {
  it('shows a loading state, then the top result and the server sections with their kinds', async () => {
    const reply = deferred<ReturnType<typeof fullPage>>();
    renderSearch(portsWith({ search: () => reply.promise }), PATH);

    expect(await screen.findByText('Searching…')).toBeInTheDocument();
    reply.resolve(fullPage());

    expect(await screen.findByRole('heading', { name: 'Top result' })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Songs' })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Albums' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Dawn' })).toHaveAttribute(
      'href',
      '/album/deezer/200?q=Dawn+Ada+Artist&sid=search-1',
    );
    expect(rowOf('Dawn')).toHaveTextContent('3 of 10 in your library');
    expect(screen.getByRole('button', { name: 'See all songs' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'See all albums' })).not.toBeInTheDocument();
  });

  it('announces how many results there are', async () => {
    renderSearch(portsWith({ search: () => Promise.resolve(fullPage()) }), PATH);

    await screen.findByRole('heading', { name: 'Top result' });

    expect(screen.getByText('3 results')).toBeInTheDocument();
  });

  it('names every button with visible text by a name that contains that text', async () => {
    renderSearch(portsWith({ search: () => Promise.resolve(fullPage()) }), PATH);
    await screen.findByRole('heading', { name: 'Top result' });

    const mismatched = screen
      .getAllByRole('button')
      .filter((button) => {
        const visible = (button.textContent ?? '').trim();
        const label = button.getAttribute('aria-label');
        return visible !== '' && label !== null && !label.includes(visible);
      })
      .map((button) => button.textContent);

    expect(mismatched).toEqual([]);
  });

  it('[discover.retry] says what failed and searches again on request', async () => {
    const script = scriptedSearch([new Error('down'), fullPage()]);
    const recorded = recordingTelemetry();
    const user = renderSearch(portsWith({ search: script.search }), PATH, recorded.telemetry);

    expect(await screen.findByRole('alert')).toHaveTextContent(SEARCH_FAILED);
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('heading', { name: 'Top result' })).toBeInTheDocument();
    expect(script.queries).toEqual(['first light', 'first light']);
    expect(performedActions(recorded)).toContainEqual({ action: 'discover.retry' });
  });

  it('says there are no matches, and keeps the box so the person can edit', async () => {
    renderSearch(portsWith({ search: () => Promise.resolve(pageOf()) }), PATH);

    expect(await screen.findByText(NO_MATCHES)).toHaveTextContent('first light');
    expect(screen.getByRole('combobox')).toHaveValue('first light');
  });

  it('warns that some results may be missing when a provider did not answer', async () => {
    renderSearch(
      portsWith({ search: () => Promise.resolve({ ...fullPage(), partial: true }) }),
      PATH,
    );

    expect(await screen.findByRole('note')).toHaveTextContent('Some results may be missing');
  });

  it('[discover.original.search] offers the original query when the server corrected it, and records the choice', async () => {
    const recorded = recordingTelemetry();
    const user = renderSearch(
      portsWith({
        search: () =>
          Promise.resolve({
            ...fullPage(),
            correctedQuery: 'first light',
            originalQuery: 'frist lite',
          }),
      }),
      PATH,
      recorded.telemetry,
    );

    expect(await screen.findByText(SHOWING_FOR)).toHaveTextContent('first light');
    const link = screen.getByRole('link', { name: SEARCH_INSTEAD });
    expect(link).toHaveAttribute('href', '/search?q=frist+lite');
    await user.click(link);

    expect(performedActions(recorded)).toContainEqual({ action: 'discover.original.search' });
  });

  it('[discover.filter.select] filters by kind with the chips and shows an empty kind plainly', async () => {
    const user = renderSearch(portsWith({ search: () => Promise.resolve(fullPage()) }), PATH);
    await screen.findByRole('heading', { name: 'Top result' });
    expect(screen.getByRole('button', { name: 'All' })).toHaveAttribute('aria-pressed', 'true');

    await user.click(screen.getByRole('button', { name: 'Albums' }));

    expect(screen.getByRole('button', { name: 'Albums' })).toHaveAttribute('aria-pressed', 'true');
    expect(screen.getByRole('link', { name: 'Dawn' })).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'First Light' })).not.toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Top result' })).not.toBeInTheDocument();
  });

  it('opens a kind from See all of its section', async () => {
    const user = renderSearch(portsWith({ search: () => Promise.resolve(fullPage()) }), PATH);

    await user.click(await screen.findByRole('button', { name: 'See all songs' }));

    expect(screen.getByRole('button', { name: 'Songs' })).toHaveAttribute('aria-pressed', 'true');
  });

  it('[discover.more.load] loads more of a kind, and keeps what is shown when the next page fails, then retries', async () => {
    const more = hitOf({
      title: 'Second Wind',
      favoriteKey: 'fav-2',
      sources: [{ provider: 'deezer', externalId: '101' }],
    });
    const script = scriptedSearch([
      { ...fullPage(), hasMore: true },
      new Error('down'),
      pageOf({ offset: FIRST_PAGE_SIZE, results: [more] }),
    ]);
    const user = renderSearch(portsWith({ search: script.search }), PATH);
    await screen.findByRole('heading', { name: 'Top result' });
    await user.click(screen.getByRole('button', { name: 'Songs' }));

    await user.click(screen.getByRole('button', { name: 'Load more' }));
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load.");
    expect(screen.getByRole('link', { name: 'First Light' })).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Try loading more again' }));
    expect(await screen.findByRole('link', { name: 'Second Wind' })).toBeInTheDocument();
    expect(script.offsets).toEqual([0, FIRST_PAGE_SIZE, FIRST_PAGE_SIZE]);
    expect(screen.queryByRole('button', { name: LOAD_MORE })).not.toBeInTheDocument();
  });

  it('shows a result of a kind it does not know as plain text with no link', async () => {
    renderSearch(
      portsWith({
        search: () =>
          Promise.resolve(
            pageOf({
              results: [UNKNOWN],
              sections: [{ kind: 'other', hasMore: true, items: [UNKNOWN] }],
            }),
          ),
      }),
      PATH,
    );

    expect(await screen.findByText('Mystery Item', OUTSIDE_ARTWORK)).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'More results' })).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Mystery Item' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: SEE_ALL })).not.toBeInTheDocument();
  });
});

describe('what a person can do with a result', () => {
  it('saves a track once however often the button is pressed, and says it is saving', async () => {
    const reply = deferred<SavedTrack>();
    const added: string[] = [];
    const user = renderSearch(
      portsWith(
        { search: () => Promise.resolve(fullPage()) },
        {
          library: {
            addTrack: (track) => {
              added.push(track.title);
              return reply.promise;
            },
          },
        },
      ),
      PATH,
    );
    const save = await screen.findByRole('button', { name: 'Save First Light to your library' });

    await user.click(save);
    expect(await screen.findByText('Saving…')).toBeVisible();

    expect(screen.queryByRole('button', { name: 'Save First Light to your library' })).toBeNull();
    expect(added).toEqual(['First Light']);
    reply.resolve({ id: 'track-1', status: 'pending' });
  });

  it('keeps the page and says what failed when a save fails, so it can be retried', async () => {
    const user = renderSearch(
      portsWith(
        { search: () => Promise.resolve(fullPage()) },
        {
          library: {
            addTrack: () => Promise.reject(new Error('down')),
          },
        },
      ),
      PATH,
    );

    await user.click(
      await screen.findByRole('button', { name: 'Save First Light to your library' }),
    );

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't save First Light.");
    expect(screen.getByRole('button', { name: 'Save First Light to your library' })).toBeEnabled();
  });

  it('[acquisition.track.retry] retries the download of a failed track by its owned id', async () => {
    const retried: string[] = [];
    const failed = hitOf({ ownedTrackId: 'track-9', ownedStatus: 'failed' });
    const user = renderSearch(
      portsWith(
        {
          search: () =>
            Promise.resolve(
              pageOf({
                results: [failed],
                sections: [{ kind: 'track', hasMore: false, items: [failed] }],
              }),
            ),
        },
        {
          downloads: {
            retry: (id) => {
              retried.push(id);
              return Promise.resolve({ kind: 'started' });
            },
          },
        },
      ),
      PATH,
    );

    await user.click(await screen.findByRole('button', { name: 'Retry saving First Light' }));

    await waitFor(() => {
      expect(retried).toEqual(['track-9']);
    });
  });

  it('offers Save for a song that is gone, though the unreleased songs are still loading', async () => {
    const failed = hitOf({ ownedTrackId: 'track-9', ownedStatus: 'failed' });
    const user = renderSearch(
      portsWith(
        {
          search: scriptedSearch([onePage(failed), onePage(TRACK)]).search,
          searchUnreleased: loadsOnce([]),
        },
        {
          downloads: {
            retry: () => Promise.resolve({ kind: 'refused', why: 'It is gone.' }),
          },
        },
      ),
      PATH,
    );

    await user.click(await screen.findByRole('button', { name: 'Retry saving First Light' }));

    expect(
      await screen.findByRole('button', { name: 'Save First Light to your library' }),
    ).toBeEnabled();
  });

  it('[discover.favorite.toggle] toggles a favourite at once and sends the change', async () => {
    const added: string[] = [];
    const stored: FavoriteEntry[] = [];
    const user = renderSearch(
      portsWith(
        { search: () => Promise.resolve(fullPage()) },
        {
          favorites: {
            list: () => Promise.resolve({ items: [...stored], total: stored.length }),
            add: (ref) => {
              added.push(`${ref.title}:${ref.source?.provider}:${ref.source?.externalId}`);
              stored.push({ ...ref, key: 'fav-1', imageUrl: null });
              return Promise.resolve();
            },
            remove: () => Promise.resolve(),
          },
        },
      ),
      PATH,
    );
    const heart = await screen.findByRole('button', { name: 'Add First Light to favourites' });
    await flushPromises();

    await user.click(heart);

    expect(
      await screen.findByRole('button', { name: 'Remove First Light from favourites' }),
    ).toHaveAttribute('aria-pressed', 'true');
    expect(added).toEqual(['First Light:deezer:100']);
  });

  it('[discover.result.play] plays an owned track through the player port and shows that the player is coming', async () => {
    const owned = hitOf({ ownedTrackId: 'track-1', ownedStatus: 'ready' });
    const played = recordingPlayback('The player is coming soon.');
    const recorded = recordingTelemetry();
    const user = renderSearch(
      portsWith(
        {
          search: () =>
            Promise.resolve(
              pageOf({
                results: [owned],
                sections: [{ kind: 'track', hasMore: false, items: [owned] }],
              }),
            ),
        },
        { playback: played.port },
      ),
      PATH,
      recorded.telemetry,
    );

    await user.click(await screen.findByRole('button', { name: 'Play First Light' }));

    expect(performedActions(recorded)).toContainEqual({ action: 'discover.result.play' });
    expect(played.requests).toEqual([
      {
        kind: 'library',
        tracks: [
          {
            trackId: 'track-1',
            title: 'First Light',
            artist: 'Ada Artist',
            artworkUrl: null,
            durationSeconds: null,
            searchId: 'search-1',
          },
        ],
      },
    ]);
    expect(await screen.findByText('The player is coming soon.')).toBeInTheDocument();
  });
});

describe('the unreleased tracks', () => {
  const unreleased = unreleasedHitOf({
    artistName: 'Ada Artist',
    releaseDate: '2026-12-24',
    versions: [
      versionOf({ title: 'Demo', label: 'Early demo', quality: 'Low' }),
      versionOf({ title: 'Mix' }),
      versionOf({ title: 'Final' }),
    ],
    openUrl: 'https://genius.example/lost-demo',
    openHost: 'genius.example',
    offStreaming: true,
  });

  it('lists them with a link that opens safely in a new tab, only when there is a link', async () => {
    const noLink = {
      ...unreleased,
      identityKey: 'u-2',
      title: 'Quiet Take',
      openUrl: null,
      openHost: null,
    };
    const user = renderSearch(
      portsWith({
        search: () => Promise.resolve(fullPage()),
        searchUnreleased: () => Promise.resolve([unreleased, noLink]),
      }),
      PATH,
    );
    await user.click(await screen.findByRole('button', { name: 'Unreleased' }));

    const link = await screen.findByRole('link', { name: 'Open Lost Demo on genius.example' });
    expect(link).toHaveAttribute('target', '_blank');
    expect(link).toHaveAttribute('rel', 'noreferrer noopener');
    expect(link).toHaveAttribute('href', 'https://genius.example/lost-demo');
    expect(rowOf('Lost Demo')).toHaveTextContent('3 versions');
    expect(within(rowOf('Quiet Take')).queryByRole('link')).not.toBeInTheDocument();
  });

  it('titles each track one level under the page title in the Unreleased view, and under its section heading in the preview', async () => {
    const user = renderSearch(
      portsWith({
        search: () => Promise.resolve(fullPage()),
        searchUnreleased: () => Promise.resolve([unreleased]),
      }),
      PATH,
    );

    const preview = await screen.findByRole('heading', { name: 'Lost Demo' });
    expect(preview.tagName).toBe('H3');

    await user.click(await screen.findByRole('button', { name: 'Unreleased' }));

    expect(await screen.findByRole('heading', { level: 2, name: 'Lost Demo' })).toBeVisible();
  });

  it('offers Save for one that is gone, though the results are still loading', async () => {
    const unsaved = unreleasedHitOf({
      artistName: 'Ada Artist',
      audioLinks: [{ provider: 'youtube', externalId: 'abc' }],
    });
    const failed: typeof unsaved = { ...unsaved, ownedTrackId: 'track-9', ownedStatus: 'failed' };
    const lists = [[failed]];
    const user = renderSearch(
      portsWith(
        {
          search: loadsOnce(fullPage()),
          searchUnreleased: () => Promise.resolve(lists.shift() ?? [unsaved]),
        },
        { downloads: { retry: () => Promise.resolve({ kind: 'refused', why: 'It is gone.' }) } },
      ),
      PATH,
    );

    await user.click(await screen.findByRole('button', { name: 'Retry saving Lost Demo' }));

    expect(
      await screen.findByRole('button', { name: 'Save Lost Demo to your library' }),
    ).toBeEnabled();
  });

  it('only notes quietly that they are unavailable when their search fails', async () => {
    renderSearch(
      portsWith({
        search: () => Promise.resolve(fullPage()),
        searchUnreleased: () => Promise.reject(new Error('down')),
      }),
      PATH,
    );

    expect(await screen.findByText(UNRELEASED_FAILED)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Try again' })).toBeVisible();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Top result' })).toBeInTheDocument();
  });
});

describe('the events the results send', () => {
  it('[track-detail.result.open] sends result_tapped when a result is opened', async () => {
    const { telemetry, events } = recordingTelemetry();
    const user = renderSearch(
      portsWith({ search: () => Promise.resolve(pageOf({ results: [hitOf()] })) }),
      PATH,
      telemetry,
    );

    await user.click(await screen.findByRole('link', { name: 'First Light' }));

    expect(typesOf(events)).toEqual(expect.arrayContaining(['result_tapped', 'result_picked']));
    expect(events.find((event) => event.type === 'result_picked')).toMatchObject({
      payload: { position: 0, kind: 'track', via: 'click' },
    });
  });

  it('sends search_ended with no_pick false when a result is picked', async () => {
    const visibility = fakeVisibility();
    const { telemetry, events } = recordingTelemetry();
    const user = renderSearch(
      portsWith(
        { search: () => Promise.resolve(firstPage()) },
        { watchVisibility: visibility.watch },
      ),
      PATH,
      telemetry,
    );
    await screen.findByRole('heading', { name: 'Songs' });
    act(() => {
      visibility.reveal(HALF);
    });

    await user.click(screen.getByRole('link', { name: 'First Light' }));

    await waitFor(() => {
      expect(events.find((event) => event.type === 'search_ended')).toMatchObject({
        search_id: 'search-1',
        payload: { no_pick: false },
      });
    });
  });

  it('sends scrolled_to_end_of_page on Load more, then next_page_shown when the page arrives', async () => {
    const { telemetry, events } = recordingTelemetry();
    const script = scriptedSearch([
      firstPage(),
      pageOf({ offset: FIRST_PAGE_SIZE, results: [MORE] }),
    ]);
    const user = renderSearch(portsWith({ search: script.search }), PATH, telemetry);
    await user.click(await screen.findByRole('button', { name: 'Songs' }));

    await user.click(screen.getByRole('button', { name: 'Load more' }));

    await screen.findByRole('link', { name: 'Second Wind' });
    await waitFor(() => {
      const types = events.map((event) => event.type);
      expect(types).toEqual(expect.arrayContaining(['scrolled_to_end_of_page', 'next_page_shown']));
      expect(types.indexOf('scrolled_to_end_of_page')).toBeLessThan(
        types.indexOf('next_page_shown'),
      );
    });
  });
});
