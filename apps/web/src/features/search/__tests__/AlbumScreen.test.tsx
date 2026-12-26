import type { SearchPorts } from '@features/search';
import {
  PLAYER_NOTICE,
  portsResolving,
  renderDetail,
} from '@features/search/__tests__/detailHarness';
import type { AlbumPage } from '@features/search/core/albumPage';
import type { Hit, HitSource } from '@features/search/core/hit';
import type { NewTrack } from '@features/search/core/newTrack';
import type { LibraryTrackPage, SavedTrack } from '@features/search/core/owned';
import { strings } from '@generated/strings';
import { expectAccessible } from '@testing/axe';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { OUTSIDE_ARTWORK } from '@testing/outsideArtwork';
import { albumPageOf, hitOf, libraryPageOf, pageOf, recordingPlayback } from '@testing/searchFakes';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { act, screen, waitFor } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

const ALBUM_ID = 'MPREb_dawnAlbum01';
const PATH = `/album/youtube/${ALBUM_ID}?q=dawn+ada+artist`;
const LIBRARY_TOTAL = 2;
const TWO_TRACKS = 2;
const YEAR = 2019;
const REFRESH_MS = 5_000;
const SETTLE_MS = 2_000;
const TWO_ASKS = 2;
const OWNED_TRACK = hitOf({
  title: 'Opening',
  sources: [{ provider: 'youtube', externalId: 'dawnSong001' }],
  album: 'Dawn',
  ownedTrackId: 'lib-1',
  ownedStatus: 'ready',
});
const OTHER_TRACK = hitOf({
  title: 'Closing',
  sources: [{ provider: 'youtube', externalId: 'dawnSong002' }],
  album: 'Dawn',
});
const NOT_SEARCHED = hitOf({
  kind: 'album',
  title: 'Not this one',
  sources: [{ provider: 'youtube', externalId: ALBUM_ID }],
});

function pageWith(tracks: readonly Hit[], about: Partial<AlbumPage['about']> = {}): AlbumPage {
  const base = albumPageOf();
  return { about: { ...base.about, ...about }, tracks };
}

function albumPorts(page: AlbumPage | null, patch: Parameters<typeof portsResolving>[1] = {}) {
  return portsResolving(NOT_SEARCHED, {
    ...patch,
    detail: { albumPage: () => Promise.resolve(page), ...patch.detail },
  });
}

function libraryPage(): LibraryTrackPage {
  return libraryPageOf({
    total: LIBRARY_TOTAL,
    items: [
      {
        id: 'lib-1',
        title: 'Opening',
        artist: 'Ada Artist',
        album: 'Dawn',
        durationSeconds: 61,
        status: 'ready',
      },
      {
        id: 'lib-2',
        title: 'Closing',
        artist: 'Ada Artist',
        album: 'Dawn',
        durationSeconds: null,
        status: 'pending',
      },
    ],
  });
}

describe('the album page', () => {
  it('a11y: the album page has no axe violations', async () => {
    renderDetail(PATH, albumPorts(pageWith([OWNED_TRACK, OTHER_TRACK])));
    await screen.findByText('Closing', OUTSIDE_ARTWORK);

    await expectAccessible();
  });

  it('asks the album page by the id in the path, without a search', async () => {
    const asked: HitSource[] = [];
    let searches = 0;
    const ports = albumPorts(null, {
      search: {
        search: () => {
          searches += 1;
          return Promise.reject(new Error('the album page searched'));
        },
      },
      detail: {
        albumPage: (source) => {
          asked.push(source);
          return Promise.resolve(pageWith([OTHER_TRACK]));
        },
      },
    });
    renderDetail(PATH, ports);

    expect(await screen.findByRole('heading', { name: 'Dawn' })).toBeVisible();
    expect(asked).toEqual([{ provider: 'youtube', externalId: ALBUM_ID }]);
    expect(searches).toBe(0);
  });

  it('shows the album the server sent: its artists, year, explicit mark and how many of its songs are in the library', async () => {
    const page = pageWith([OWNED_TRACK, OTHER_TRACK], {
      artists: ['Ada Artist', 'Bo Guest'],
      year: YEAR,
      explicit: true,
    });
    renderDetail(PATH, albumPorts(page));

    expect(await screen.findByRole('heading', { name: 'Dawn' })).toBeVisible();
    expect(screen.getByText('Album · Ada Artist, Bo Guest · 2019')).toBeVisible();
    expect(screen.getByText(strings.search.mark.explicit.status)).toBeVisible();
    expect(screen.getByText('1 of 2 in your library')).toBeVisible();
  });

  it('favourites the album under the key the server sent', async () => {
    const added: string[] = [];
    const page = pageWith([OTHER_TRACK], { favoriteKey: 'ada artist|dawn' });
    const user = renderDetail(
      PATH,
      albumPorts(page, {
        favorites: {
          list: () => Promise.resolve({ items: [], total: 0 }),
          add: (ref) => {
            added.push(`${ref.kind}:${ref.title}:${ref.subtitle ?? ''}`);
            return Promise.resolve();
          },
        },
      }),
    );
    await screen.findByRole('heading', { name: 'Dawn' });
    await flushPromises();

    await user.click(screen.getByRole('button', { name: 'Favourite' }));

    expect(added).toEqual(['album:Dawn:Ada Artist']);
  });

  it('shows the album is a favourite when its key is in the list', async () => {
    const page = pageWith([OTHER_TRACK], { favoriteKey: 'ada artist|dawn' });
    const favourite = {
      key: 'ada artist|dawn',
      kind: 'album' as const,
      title: 'Dawn',
      subtitle: 'Ada Artist',
      imageUrl: null,
      source: null,
    };
    renderDetail(
      PATH,
      albumPorts(page, {
        favorites: { list: () => Promise.resolve({ items: [favourite], total: 1 }) },
      }),
    );

    expect(await screen.findByRole('button', { name: 'Favourited' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
  });

  it.each([
    ['ep', 'EP · Ada Artist · 2019'],
    ['single', 'Single · Ada Artist · 2019'],
  ] as const)('names a %s by its type in the header', async (releaseType, line) => {
    const page = pageWith([OTHER_TRACK], { artists: ['Ada Artist'], year: YEAR, releaseType });
    renderDetail(PATH, albumPorts(page));

    expect(await screen.findByRole('heading', { name: 'Dawn' })).toBeVisible();
    expect(screen.getByText(line)).toBeVisible();
  });

  it('keeps the page it shows when the refresh while a song downloads fails', async () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval'] });
    try {
      let asks = 0;
      const downloading = hitOf({ ...OTHER_TRACK, ownedTrackId: 'lib-2', ownedStatus: 'pending' });
      const ports = albumPorts(null, {
        detail: {
          albumPage: () => {
            asks += 1;
            return asks === 1
              ? Promise.resolve(pageWith([downloading]))
              : Promise.reject(new Error('down'));
          },
        },
      });
      renderDetail(PATH, ports);
      await act(() => vi.advanceTimersByTimeAsync(0));
      expect(screen.getByRole('heading', { name: 'Dawn' })).toBeVisible();

      await act(() => vi.advanceTimersByTimeAsync(REFRESH_MS));
      await act(() => vi.advanceTimersByTimeAsync(SETTLE_MS));

      expect(asks).toBe(TWO_ASKS);
      expect(screen.getByRole('heading', { name: 'Dawn' })).toBeVisible();
      expect(screen.getByText('Closing', OUTSIDE_ARTWORK)).toBeVisible();
      expect(screen.queryByRole('button', { name: 'Try again' })).not.toBeInTheDocument();
    } finally {
      vi.useRealTimers();
    }
  });

  it('shows the type, label, genres, rating and copyright the server sent', async () => {
    const page = pageWith([OTHER_TRACK], {
      releaseType: 'live',
      label: 'Harbour Records',
      genres: ['surf rock'],
      copyright: '2019 Harbour Records',
    });
    renderDetail(PATH, albumPorts(page));

    expect(await screen.findByText('Harbour Records')).toBeVisible();
    expect(screen.getByText(strings.search.release.live.title)).toBeVisible();
    expect(screen.getByText('surf rock')).toBeVisible();
    expect(screen.getByText('2019 Harbour Records')).toBeVisible();
  });

  it('opens the album in its source from a link that leaves the app', async () => {
    renderDetail(PATH, albumPorts(pageWith([OTHER_TRACK])));

    const link = await screen.findByRole('link', { name: 'Open in YouTube' });
    expect(link).toHaveAttribute('href', `https://music.youtube.com/browse/${ALBUM_ID}`);
    expect(link).toHaveAttribute('target', '_blank');
    expect(link).toHaveAttribute('rel', expect.stringContaining('noopener'));
  });

  it('lists the tracks in server order', async () => {
    renderDetail(PATH, albumPorts(pageWith([OWNED_TRACK, OTHER_TRACK])));

    await screen.findByText('Closing', OUTSIDE_ARTWORK);
    const rows = screen.getAllByRole('listitem');
    expect(rows[0]).toHaveTextContent('Opening');
    expect(rows[1]).toHaveTextContent('Closing');
  });

  it('says the album has no songs when the server sent none', async () => {
    renderDetail(PATH, albumPorts(pageWith([])));

    expect(await screen.findByRole('heading', { name: 'Dawn' })).toBeVisible();
    expect(screen.getByText(strings.search.album.tracks.empty)).toBeVisible();
  });

  it('says it cannot find the album when the server has no page for it', async () => {
    renderDetail(PATH, albumPorts(null));

    expect(await screen.findByRole('heading', { name: "We couldn't find that" })).toBeVisible();
  });

  it('says it cannot find an album whose path names another provider, and asks nothing', async () => {
    let asked = 0;
    const deezerAlbum = hitOf({
      ...NOT_SEARCHED,
      sources: [{ provider: 'deezer', externalId: '100' }],
    });
    const ports = albumPorts(null, {
      search: { search: () => Promise.resolve(pageOf({ results: [deezerAlbum] })) },
      detail: {
        albumPage: () => {
          asked += 1;
          return Promise.resolve(pageWith([]));
        },
      },
    });
    renderDetail('/album/deezer/100?q=dawn', ports);

    expect(await screen.findByRole('heading', { name: "We couldn't find that" })).toBeVisible();
    expect(asked).toBe(0);
  });

  it('[album-detail.tracks.play-all] plays the tracks that are in the library and tells the person the player is coming', async () => {
    const playback = recordingPlayback(PLAYER_NOTICE);
    const recorded = recordingTelemetry();
    const ports = albumPorts(pageWith([OWNED_TRACK, OTHER_TRACK]), { playback: playback.port });
    const user = renderDetail(PATH, ports, recorded.telemetry);

    await user.click(await screen.findByRole('button', { name: 'Play 1' }));

    expect(performedActions(recorded)).toEqual([{ action: 'album-detail.tracks.play-all' }]);
    expect(playback.requests).toEqual([
      {
        kind: 'library',
        tracks: [
          {
            trackId: 'lib-1',
            title: 'Opening',
            artist: 'Ada Artist',
            artworkUrl: null,
            durationSeconds: null,
          },
        ],
      },
    ]);
    expect(screen.getByText(PLAYER_NOTICE)).toBeVisible();
  });

  it('disables play and says why when none of the tracks is in the library', async () => {
    renderDetail(PATH, albumPorts(pageWith([OTHER_TRACK])));

    expect(await screen.findByRole('heading', { name: 'Dawn' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Play' })).toBeDisabled();
    expect(screen.getByText('Save songs to your library to play them here.')).toBeVisible();
  });

  it('lists the library tracks asked for with the identity key the server sent for the album', async () => {
    const asked: unknown[] = [];
    const ports = albumPorts(pageWith([OTHER_TRACK], { identityKey: 'dawn|ada artist bo guest' }), {
      detail: {
        libraryTracks: (filter) => {
          asked.push(filter);
          return Promise.resolve(libraryPage());
        },
      },
    });
    renderDetail(PATH, ports);

    expect(await screen.findByText('2 songs in your library')).toBeVisible();
    expect(asked).toEqual([{ by: 'album', identityKey: 'dawn|ada artist bo guest' }]);
  });

  it('[discover.library.retry] keeps the page when the library list fails and offers a retry', async () => {
    let attempts = 0;
    const recorded = recordingTelemetry();
    const ports = albumPorts(pageWith([OTHER_TRACK]), {
      detail: {
        libraryTracks: () => {
          attempts += 1;
          return attempts === 1
            ? Promise.reject(new Error('down'))
            : Promise.resolve(libraryPage());
        },
      },
    });
    const user = renderDetail(PATH, ports, recorded.telemetry);

    expect(await screen.findByRole('heading', { name: 'Dawn' })).toBeVisible();
    await user.click(await screen.findByRole('button', { name: 'Try again' }));

    expect(await screen.findByText('2 songs in your library')).toBeVisible();
    expect(performedActions(recorded)).toEqual([{ action: 'discover.library.retry' }]);
  });

  it('[album-detail.load.retry] offers a retry when the album page could not be loaded', async () => {
    let attempts = 0;
    const recorded = recordingTelemetry();
    const ports = albumPorts(null, {
      detail: {
        albumPage: () => {
          attempts += 1;
          return attempts === 1
            ? Promise.reject(new Error('down'))
            : Promise.resolve(pageWith([OTHER_TRACK]));
        },
      },
    });
    const user = renderDetail(PATH, ports, recorded.telemetry);

    await user.click(await screen.findByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('heading', { name: 'Dawn' })).toBeInTheDocument();
    expect(performedActions(recorded)).toEqual([{ action: 'album-detail.load.retry' }]);
  });

  describe('save all', () => {
    const SAVE_ALL = 'Save 2 songs to your library';
    const FIRST = hitOf({ title: 'Opening', identityKey: 'k1', album: null });
    const SECOND = hitOf({
      title: 'Closing',
      identityKey: 'k2',
      album: null,
      sources: [{ provider: 'youtube', externalId: 'dawnSong002' }],
    });
    const OWNED = hitOf({ ...OWNED_TRACK, title: 'Interlude', identityKey: 'k3' });

    function withTracks(addTrack: SearchPorts['library']['addTrack']) {
      return albumPorts(pageWith([FIRST, SECOND, OWNED]), { library: { addTrack } });
    }

    it('[album-detail.tracks.save-all] saves every track the server says is not in the library, with the album as fallback', async () => {
      const saved: NewTrack[] = [];
      const user = renderDetail(
        PATH,
        withTracks((track) => {
          saved.push(track);
          return Promise.resolve({ id: `id-${track.title}`, status: 'pending' });
        }),
      );

      await user.click(await screen.findByRole('button', { name: SAVE_ALL }));

      expect(await screen.findByText('Saved 2 to your library.')).toBeVisible();
      expect(saved.map((track) => [track.title, track.album])).toEqual([
        ['Opening', 'Dawn'],
        ['Closing', 'Dawn'],
      ]);
    });

    it('says how many failed, keeps the button, and can be retried', async () => {
      let attempts = 0;
      const user = renderDetail(
        PATH,
        withTracks((track) => {
          attempts += 1;
          return track.title === 'Closing'
            ? Promise.reject(new Error('down'))
            : Promise.resolve({ id: 'id-1', status: 'pending' });
        }),
      );

      await user.click(await screen.findByRole('button', { name: SAVE_ALL }));

      expect(
        await screen.findByText('Saved 1, but 1 could not be saved. Try again.'),
      ).toBeVisible();
      expect(screen.getByRole('button', { name: SAVE_ALL })).toBeEnabled();
      expect(attempts).toBe(TWO_TRACKS);
    });

    it('is disabled while saving, so a second press cannot send twice', async () => {
      const gate = deferred<SavedTrack>();
      let calls = 0;
      const user = renderDetail(
        PATH,
        withTracks(() => {
          calls += 1;
          return gate.promise;
        }),
      );

      await user.click(await screen.findByRole('button', { name: SAVE_ALL }));

      expect(await screen.findByText('Saving…')).toBeVisible();
      expect(screen.queryByRole('button', { name: SAVE_ALL })).not.toBeInTheDocument();
      expect(calls).toBe(TWO_TRACKS);
      gate.resolve({ id: 'x', status: 'pending' });
      await screen.findByText('Saved 2 to your library.');
    });

    it('is not offered when every track is already in the library', async () => {
      renderDetail(PATH, albumPorts(pageWith([OWNED_TRACK])));
      await screen.findByText('Opening', OUTSIDE_ARTWORK);

      expect(screen.queryByRole('button', { name: SAVE_ALL })).not.toBeInTheDocument();
      expect(
        screen.queryByRole('button', { name: 'Save 1 song to your library' }),
      ).not.toBeInTheDocument();
    });
  });
});

describe('the events the album page sends', () => {
  it('reports the album tracks it shows', async () => {
    const { telemetry, events } = recordingTelemetry();
    renderDetail(PATH, albumPorts(pageWith([OWNED_TRACK, OTHER_TRACK])), telemetry);

    await screen.findByText('Closing', OUTSIDE_ARTWORK);

    await waitFor(() => {
      expect(events.find((event) => event.type === 'detail_settled')).toMatchObject({
        payload: {
          content_status: 'ok',
          content_kind: 'album_tracks',
          complete: true,
          shown_count: TWO_TRACKS,
        },
      });
    });
  });
});
