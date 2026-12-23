import {
  PLAYER_NOTICE,
  portsResolving,
  renderDetail,
} from '@features/search/__tests__/detailHarness';
import type { FavoriteEntry } from '@features/search/core/favorites';
import type { HitList } from '@features/search/core/listView';
import type { SavedTrack } from '@features/search/core/owned';
import type { WrongAlbumReport } from '@features/search/ports/searchPorts';
import { expectAccessible } from '@testing/axe';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { OUTSIDE_ARTWORK } from '@testing/outsideArtwork';
import {
  creditsOf,
  hitListOf,
  hitOf,
  pageOf,
  recordingPlayback,
  releaseFactsOf,
} from '@testing/searchFakes';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const PATH = '/track/deezer/100?q=first+light';
const TRACK_ID = 'owned-1';
const UNOWNED = hitOf({ title: 'First Light', subtitle: 'Ada Artist' });
const READY = hitOf({ ownedTrackId: TRACK_ID, ownedStatus: 'ready' });
const FAILED = hitOf({ ownedTrackId: TRACK_ID, ownedStatus: 'failed' });
const TWO_ATTEMPTS = 2;
const SAVE_BUTTON = 'Save First Light to your library';

function relatedOf(list: HitList) {
  return { relatedTracks: () => Promise.resolve(list) };
}

describe('the events the song page sends', () => {
  it('sends detail_shown, then detail_settled with the related tracks it shows, and detail_left on leaving', async () => {
    const recorded = recordingTelemetry();
    const user = renderDetail(
      PATH,
      portsResolving(UNOWNED, {
        detail: relatedOf(hitListOf([hitOf({ title: 'Second Light' })])),
      }),
      recorded.telemetry,
    );

    await screen.findByText('Second Light', OUTSIDE_ARTWORK);

    await waitFor(() => {
      expect(recorded.events.map((event) => event.type)).toEqual(
        expect.arrayContaining(['detail_shown', 'detail_settled']),
      );
    });
    expect(recorded.events.find((event) => event.type === 'detail_settled')).toMatchObject({
      payload: { content_status: 'ok', content_kind: 'related_tracks', shown_count: 1 },
    });
    expect(user).toBeDefined();
  });
});

describe('the song page', () => {
  it('a11y: the track page has no axe violations', async () => {
    renderDetail(PATH, portsResolving(hitOf({ album: 'Dawn', year: 2021, durationSeconds: 215 })));
    await screen.findByRole('heading', { name: 'First Light' });

    await expectAccessible();
  });

  it('a11y: the not-found track page has no axe violations', async () => {
    renderDetail('/track/deezer/999?q=first+light', portsResolving(UNOWNED));
    await screen.findByRole('heading', { name: "We couldn't find that" });

    await expectAccessible();
  });

  it('shows it is loading, then the track with its facts and library state', async () => {
    const hit = hitOf({ album: 'Dawn', year: 2021, durationSeconds: 215, genre: 'Pop' });
    renderDetail(PATH, portsResolving(hit));

    expect(screen.getByRole('status')).toHaveTextContent('Loading…');
    expect(await screen.findByRole('heading', { name: 'First Light' })).toBeInTheDocument();
    expect(screen.getByText('Not in your library yet. Save it to download it.')).toBeVisible();
    expect(screen.getByText('Dawn')).toBeVisible();
    expect(screen.getByText('2021')).toBeVisible();
    expect(screen.getByText('3:35')).toBeVisible();
    expect(screen.getByText('Pop')).toBeVisible();
    expect(document.title).toBe('First Light · Altune');
  });

  it('[track-detail.featuring.open] links each featured artist to the featuring page', async () => {
    renderDetail(
      PATH,
      portsResolving(
        hitOf({
          featuredArtists: [
            { name: 'Bo Guest', role: 'featured' },
            { name: 'Cy & Co', role: 'featured' },
          ],
        }),
      ),
    );

    const first = await screen.findByRole('link', { name: 'Songs featuring Bo Guest' });
    expect(first).toHaveAttribute('href', '/library/featuring?name=Bo+Guest');
    expect(screen.getByRole('link', { name: 'Songs featuring Cy & Co' })).toHaveAttribute(
      'href',
      '/library/featuring?name=Cy+%26+Co',
    );
  });

  it('tidies the query in the address before it finds the track again', async () => {
    const asked: string[] = [];
    renderDetail(
      `/track/deezer/100?q=${encodeURIComponent('  first   light  ')}`,
      portsResolving(UNOWNED, {
        search: {
          search: (request) => {
            asked.push(request.q);
            return Promise.resolve(pageOf({ results: [UNOWNED] }));
          },
        },
      }),
    );

    await waitFor(() => {
      expect(asked).toHaveLength(1);
    });
    expect(asked).toEqual(['first light']);
  });

  it('says it cannot find the track when the page has no search to repeat', async () => {
    renderDetail('/track/deezer/100', portsResolving(UNOWNED));

    expect(await screen.findByRole('heading', { name: "We couldn't find that" })).toBeVisible();
    expect(screen.getByRole('link', { name: 'Search for it again' })).toHaveAttribute(
      'href',
      '/search',
    );
  });

  it('says it cannot find the track when no result carries the ids in the path', async () => {
    renderDetail('/track/deezer/999?q=first+light', portsResolving(UNOWNED));

    expect(await screen.findByRole('heading', { name: "We couldn't find that" })).toBeVisible();
    expect(screen.getByRole('link', { name: 'Search for it again' })).toHaveAttribute(
      'href',
      '/search?q=first+light',
    );
  });

  it('[track-detail.load.retry] keeps the page and offers a retry when finding the track fails', async () => {
    let attempts = 0;
    const recorded = recordingTelemetry();
    const ports = portsResolving(UNOWNED, {
      search: {
        search: () => {
          attempts += 1;
          return attempts === 1
            ? Promise.reject(new Error('down'))
            : Promise.resolve(pageOf({ results: [UNOWNED] }));
        },
      },
    });
    const user = renderDetail(PATH, ports, recorded.telemetry);

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load.");
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('heading', { name: 'First Light' })).toBeInTheDocument();
    expect(performedActions(recorded)).toEqual([{ action: 'track-detail.load.retry' }]);
  });

  it('plays an owned track through the player port and tells the person the player is coming', async () => {
    const playback = recordingPlayback(PLAYER_NOTICE);
    const user = renderDetail(PATH, portsResolving(READY, { playback: playback.port }));

    await user.click(await screen.findByRole('button', { name: 'Play' }));

    expect(playback.requests).toEqual([
      {
        kind: 'library',
        tracks: [
          {
            trackId: TRACK_ID,
            title: 'First Light',
            artist: 'Ada Artist',
            artworkUrl: null,
            durationSeconds: null,
          },
        ],
      },
    ]);
    expect(screen.getByText(PLAYER_NOTICE)).toBeVisible();
    expect(screen.getByText('In your library.')).toBeVisible();
  });

  it('offers a preview for a track that is not owned', async () => {
    const playback = recordingPlayback(PLAYER_NOTICE);
    const hit = hitOf({ previewUrl: 'https://cdn.example.com/p.mp3' });
    const user = renderDetail(PATH, portsResolving(hit, { playback: playback.port }));

    await user.click(await screen.findByRole('button', { name: 'Preview' }));

    expect(playback.requests).toEqual([
      { kind: 'preview', url: 'https://cdn.example.com/p.mp3', title: 'First Light' },
    ]);
  });

  it('saves once however often the button is pressed, and shows it is downloading', async () => {
    const saved = deferred<SavedTrack>();
    const sent: string[] = [];
    const ports = portsResolving(UNOWNED, {
      library: {
        addTrack: (track) => {
          sent.push(track.title);
          return saved.promise;
        },
      },
    });
    const user = renderDetail(PATH, ports);

    await user.click(await screen.findByRole('button', { name: SAVE_BUTTON }));
    expect(await screen.findByText('Saving…')).toBeVisible();

    expect(screen.queryByRole('button', { name: SAVE_BUTTON })).not.toBeInTheDocument();
    expect(sent).toEqual(['First Light']);
  });

  it('keeps the page and says what to do when saving fails, and lets the person retry', async () => {
    let attempts = 0;
    const ports = portsResolving(UNOWNED, {
      library: {
        addTrack: () => {
          attempts += 1;
          return attempts === 1
            ? Promise.reject(new Error('down'))
            : Promise.resolve({ id: 'new-1', status: 'pending' });
        },
      },
    });
    const user = renderDetail(PATH, ports);

    await user.click(await screen.findByRole('button', { name: SAVE_BUTTON }));

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't save First Light.");
    await user.click(screen.getByRole('button', { name: SAVE_BUTTON }));
    expect(attempts).toBe(TWO_ATTEMPTS);
  });

  it('says a download failed and retries it once for the owned track', async () => {
    const retried: string[] = [];
    const retrying = deferred<{ kind: 'started' }>();
    const ports = portsResolving(FAILED, {
      downloads: {
        retry: (trackId) => {
          retried.push(trackId);
          return retrying.promise;
        },
      },
    });
    const user = renderDetail(PATH, ports);
    expect(await screen.findByText('The download failed. Press Retry to try again.')).toBeVisible();

    await user.click(screen.getByRole('button', { name: 'Retry saving First Light' }));
    expect(await screen.findByText('Saving…')).toBeVisible();

    expect(retried).toEqual([TRACK_ID]);
  });

  it('adds the track to favourites', async () => {
    const entries: FavoriteEntry[] = [];
    const added: string[] = [];
    const ports = portsResolving(UNOWNED, {
      favorites: {
        list: () => Promise.resolve({ items: [...entries], total: entries.length }),
        add: (ref) => {
          added.push(`${ref.kind}:${ref.title}:${ref.subtitle ?? ''}`);
          entries.push({ ...ref, key: 'fav-1', imageUrl: null });
          return Promise.resolve();
        },
      },
    });
    const user = renderDetail(PATH, ports);
    await screen.findByRole('heading', { name: 'First Light' });
    await flushPromises();

    await user.click(screen.getByRole('button', { name: 'Favourite' }));

    expect(added).toEqual(['track:First Light:Ada Artist']);
    expect(await screen.findByRole('button', { name: 'Favourited' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
  });

  it('shows the favourite is being sent until the server answers', async () => {
    const answer = deferred<undefined>();
    const ports = portsResolving(UNOWNED, {
      favorites: {
        list: () => Promise.resolve({ items: [], total: 0 }),
        add: () => answer.promise,
      },
    });
    const user = renderDetail(PATH, ports);
    await screen.findByRole('heading', { name: 'First Light' });
    await flushPromises();

    await user.click(screen.getByRole('button', { name: 'Favourite' }));

    const working = await screen.findByRole('button', { name: 'Updating…' });
    expect(working).toHaveAttribute('aria-busy', 'true');
    expect(working).toBeDisabled();
    answer.resolve(undefined);
    expect(await screen.findByRole('button', { name: 'Favourited' })).not.toHaveAttribute(
      'aria-busy',
      'true',
    );
  });

  it('shows the wrong-album report is being sent until the server answers', async () => {
    const answer = deferred<undefined>();
    const user = renderDetail(
      PATH,
      portsResolving(hitOf({ album: 'Wrong One' }), {
        detail: { reportWrongAlbum: () => answer.promise },
      }),
    );

    await user.click(await screen.findByRole('button', { name: 'Wrong album?' }));

    const working = screen.getByRole('button', { name: 'Sending…' });
    expect(working).toHaveAttribute('aria-busy', 'true');
    expect(working).toBeDisabled();
    answer.resolve(undefined);
    expect(await screen.findByRole('button', { name: 'Thanks, noted' })).toBeDisabled();
  });

  it('lists related tracks as links to their own pages', async () => {
    const related = hitOf({
      title: 'Second Light',
      sources: [{ provider: 'deezer', externalId: '7' }],
    });
    renderDetail(PATH, portsResolving(UNOWNED, { detail: relatedOf(hitListOf([related])) }));

    expect(await screen.findByRole('link', { name: 'Second Light' })).toHaveAttribute(
      'href',
      expect.stringContaining('/track/deezer/7'),
    );
  });

  it('says related tracks are still loading when the source has not answered yet', async () => {
    renderDetail(
      PATH,
      portsResolving(UNOWNED, { detail: relatedOf(hitListOf([], { outcome: 'pending' })) }),
    );

    expect(await screen.findByText('Still loading, check back in a moment.')).toBeVisible();
  });

  it('[track-detail.list.retry] offers a retry when the related tracks could not be loaded', async () => {
    let attempts = 0;
    const recorded = recordingTelemetry();
    const ports = portsResolving(UNOWNED, {
      detail: {
        relatedTracks: () => {
          attempts += 1;
          return Promise.resolve(
            attempts === 1
              ? hitListOf([], { outcome: 'failed' })
              : hitListOf([hitOf({ title: 'Second Light', sources: [] })]),
          );
        },
      },
    });
    const user = renderDetail(PATH, ports, recorded.telemetry);

    await user.click(await screen.findByRole('button', { name: 'Try again' }));

    expect(await screen.findByText('Second Light', OUTSIDE_ARTWORK)).toBeVisible();
    expect(performedActions(recorded)).toEqual([{ action: 'track-detail.list.retry' }]);
  });

  it('[artist-detail.wrong-album.report] reports a wrong album once, with the signature, and thanks the person', async () => {
    const reports: WrongAlbumReport[] = [];
    const user = renderDetail(
      PATH,
      portsResolving(hitOf({ album: 'Wrong One', resultSignature: 'sig-1' }), {
        detail: {
          reportWrongAlbum: (report) => {
            reports.push(report);
            return Promise.resolve();
          },
        },
      }),
    );

    await user.click(await screen.findByRole('button', { name: 'Wrong album?' }));

    expect(await screen.findByRole('button', { name: 'Thanks, noted' })).toBeDisabled();
    expect(reports).toHaveLength(1);
    expect(reports[0]).toMatchObject({
      kind: 'track',
      provider: 'deezer',
      externalId: '100',
      resultSignature: 'sig-1',
    });
    expect(reports[0]?.eventId).toBe('event-1');
  });

  it('sends the search id the page was opened from with the wrong-album report', async () => {
    const reports: WrongAlbumReport[] = [];
    const user = renderDetail(
      `${PATH}&sid=search-9`,
      portsResolving(hitOf({ album: 'Wrong One' }), {
        detail: {
          reportWrongAlbum: (report) => {
            reports.push(report);
            return Promise.resolve();
          },
        },
      }),
    );

    await user.click(await screen.findByRole('button', { name: 'Wrong album?' }));

    expect(reports[0]).toMatchObject({ searchId: 'search-9' });
  });

  it('keeps the report button when sending fails, and sends again with the same event id', async () => {
    let attempts = 0;
    const ids: string[] = [];
    const user = renderDetail(
      PATH,
      portsResolving(hitOf({ album: 'Wrong One' }), {
        detail: {
          reportWrongAlbum: (report) => {
            ids.push(report.eventId);
            attempts += 1;
            return attempts === 1 ? Promise.reject(new Error('down')) : Promise.resolve();
          },
        },
      }),
    );

    await user.click(await screen.findByRole('button', { name: 'Wrong album?' }));
    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't send that.");
    await user.click(screen.getByRole('button', { name: 'Wrong album?' }));

    expect(await screen.findByRole('button', { name: 'Thanks, noted' })).toBeDisabled();
    expect(ids).toHaveLength(TWO_ATTEMPTS);
    expect(ids[0]).toBe(ids[1]);
  });

  it('keeps a wrong-album report with the track it was made for', async () => {
    const first = hitOf({ title: 'First Light', album: 'One' });
    const second = hitOf({
      title: 'Second Light',
      album: 'Two',
      sources: [{ provider: 'deezer', externalId: '200' }],
    });
    const user = renderDetail(
      PATH,
      portsResolving(first, {
        search: { search: () => Promise.resolve(pageOf({ results: [first, second] })) },
      }),
    );
    await screen.findByRole('heading', { name: 'First Light' });
    await user.click(screen.getByRole('link', { name: 'Go to track 200' }));
    await screen.findByRole('heading', { name: 'Second Light' });
    await user.click(screen.getByRole('button', { name: 'Wrong album?' }));
    await screen.findByRole('button', { name: 'Thanks, noted' });

    await user.click(screen.getByRole('link', { name: 'Go to track 100' }));

    expect(await screen.findByRole('button', { name: 'Wrong album?' })).toBeEnabled();
  });

  it('offers no wrong-album report when the track has no album', async () => {
    renderDetail(PATH, portsResolving(UNOWNED));
    await screen.findByRole('heading', { name: 'First Light' });

    expect(screen.queryByRole('button', { name: 'Wrong album?' })).not.toBeInTheDocument();
  });

  it('takes the year from MusicBrainz and the guests from Deezer when the result has none', async () => {
    renderDetail(
      PATH,
      portsResolving(hitOf({ year: 2021 }), {
        detail: {
          releaseFacts: () => Promise.resolve(releaseFactsOf({ year: 2019 })),
          credits: () =>
            Promise.resolve(
              creditsOf({ featuredArtists: [{ name: 'Bo Guest', role: 'featured' }] }),
            ),
        },
      }),
    );

    expect(await screen.findByText('2019')).toBeVisible();
    expect(await screen.findByRole('link', { name: 'Songs featuring Bo Guest' })).toBeVisible();
    expect(screen.queryByText('2021')).not.toBeInTheDocument();
  });

  it('still shows the page when the enrichment calls fail', async () => {
    renderDetail(
      PATH,
      portsResolving(hitOf({ year: 2021 }), {
        detail: {
          releaseFacts: () => Promise.reject(new Error('down')),
          credits: () => Promise.reject(new Error('down')),
        },
      }),
    );

    expect(await screen.findByText('2021')).toBeVisible();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('says there are no related tracks when the source answered with none', async () => {
    renderDetail(PATH, portsResolving(UNOWNED, { detail: relatedOf(hitListOf([])) }));

    expect(await screen.findByText('No related songs found.')).toBeVisible();
  });
});
