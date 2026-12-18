import type { SearchPorts } from '@features/search';
import {
  PLAYER_NOTICE,
  portsResolving,
  renderDetail,
} from '@features/search/__tests__/detailHarness';
import type { Hit, HitSource } from '@features/search/core/hit';
import type { NewTrack } from '@features/search/core/newTrack';
import type { LibraryTrackPage, SavedTrack } from '@features/search/core/owned';
import { expectAccessible } from '@testing/axe';
import { deferred } from '@testing/fakeAuthSource';
import { OUTSIDE_ARTWORK } from '@testing/outsideArtwork';
import {
  creditsOf,
  hitListOf,
  hitOf,
  libraryPageOf,
  pageOf,
  recordingPlayback,
  releaseFactsOf,
} from '@testing/searchFakes';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const PATH = '/album/deezer/100?q=dawn+ada+artist';
const OWNED_TRACKS = 3;
const ALBUM_TRACKS = 10;
const LIBRARY_TOTAL = 2;
const TWO_TRACKS = 2;
const ALBUM: Hit = hitOf({
  kind: 'album',
  title: 'Dawn',
  subtitle: 'Ada Artist',
  identityKey: 'album-key-1',
  ownedCount: OWNED_TRACKS,
  trackCount: ALBUM_TRACKS,
});
const OWNED_TRACK = hitOf({
  title: 'Opening',
  sources: [{ provider: 'deezer', externalId: '11' }],
  ownedTrackId: 'lib-1',
  ownedStatus: 'ready',
});
const OTHER_TRACK = hitOf({
  title: 'Closing',
  sources: [{ provider: 'deezer', externalId: '12' }],
});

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
    const ports = portsResolving(ALBUM, {
      detail: { albumTracks: () => Promise.resolve(hitListOf([OWNED_TRACK, OTHER_TRACK])) },
    });
    renderDetail(PATH, ports);
    await screen.findByText('Closing', OUTSIDE_ARTWORK);

    await expectAccessible();
  });

  it('shows the album with the library count the server sent', async () => {
    renderDetail(PATH, portsResolving(ALBUM));

    expect(await screen.findByRole('heading', { name: 'Dawn' })).toBeVisible();
    expect(screen.getByText('3 of 10 in your library')).toBeVisible();
  });

  it('says it cannot find the album when no result carries the ids in the path', async () => {
    renderDetail('/album/deezer/999?q=dawn', portsResolving(ALBUM));

    expect(await screen.findByRole('heading', { name: "We couldn't find that" })).toBeVisible();
  });

  it('asks for the tracks of the album with its title and artist, and lists them in server order', async () => {
    const asked: { source: HitSource; title: string; artist: string | null }[] = [];
    const ports = portsResolving(ALBUM, {
      detail: {
        albumTracks: (source, hint) => {
          asked.push({ source, title: hint.title, artist: hint.artist });
          return Promise.resolve(hitListOf([OWNED_TRACK, OTHER_TRACK]));
        },
      },
    });
    renderDetail(PATH, ports);

    const rows = await screen.findAllByRole('listitem');
    expect(rows[0]).toHaveTextContent('Opening');
    expect(rows[1]).toHaveTextContent('Closing');
    expect(asked).toEqual([
      { source: { provider: 'deezer', externalId: '100' }, title: 'Dawn', artist: 'Ada Artist' },
    ]);
  });

  it('[album-detail.tracks.play-all] plays the tracks that are in the library and tells the person the player is coming', async () => {
    const playback = recordingPlayback(PLAYER_NOTICE);
    const recorded = recordingTelemetry();
    const ports = portsResolving(ALBUM, {
      playback: playback.port,
      detail: { albumTracks: () => Promise.resolve(hitListOf([OWNED_TRACK, OTHER_TRACK])) },
    });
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
    const ports = portsResolving(ALBUM, {
      detail: { albumTracks: () => Promise.resolve(hitListOf([OTHER_TRACK])) },
    });
    renderDetail(PATH, ports);

    expect(await screen.findByRole('button', { name: 'Play' })).toBeDisabled();
    expect(screen.getByText('Save songs to your library to play them here.')).toBeVisible();
  });

  it('lists the library tracks asked for with the identity key of the album', async () => {
    const asked: unknown[] = [];
    const ports = portsResolving(ALBUM, {
      detail: {
        libraryTracks: (filter) => {
          asked.push(filter);
          return Promise.resolve(libraryPage());
        },
      },
    });
    renderDetail(PATH, ports);

    expect(await screen.findByText('2 songs in your library')).toBeVisible();
    expect(asked).toEqual([{ by: 'album', identityKey: 'album-key-1' }]);
    expect(screen.getByText('Downloading…', { exact: false })).toBeVisible();
    expect(screen.getByText('1:01 · In library')).toBeVisible();
  });

  it('asks for no library tracks when the server sent no identity key', async () => {
    const asked: unknown[] = [];
    const ports = portsResolving(hitOf({ ...ALBUM, identityKey: null }), {
      detail: {
        libraryTracks: (filter) => {
          asked.push(filter);
          return Promise.resolve(libraryPage());
        },
      },
    });
    renderDetail(PATH, ports);

    await screen.findByRole('heading', { name: 'Dawn' });

    expect(screen.queryByRole('heading', { name: 'In your library' })).not.toBeInTheDocument();
    expect(asked).toEqual([]);
  });

  it('says the tracks are still loading when the source has not answered', async () => {
    const ports = portsResolving(ALBUM, {
      detail: { albumTracks: () => Promise.resolve(hitListOf([], { outcome: 'pending' })) },
    });
    renderDetail(PATH, ports);

    expect(await screen.findByText('Still loading, check back in a moment.')).toBeVisible();
  });

  it('[album-detail.list.retry] offers a retry when the tracks could not be loaded from the source', async () => {
    let attempts = 0;
    const recorded = recordingTelemetry();
    const ports = portsResolving(ALBUM, {
      detail: {
        albumTracks: () => {
          attempts += 1;
          return Promise.resolve(
            attempts === 1 ? hitListOf([], { outcome: 'failed' }) : hitListOf([OTHER_TRACK]),
          );
        },
      },
    });
    const user = renderDetail(PATH, ports, recorded.telemetry);

    await user.click(await screen.findByRole('button', { name: 'Try again' }));

    expect(await screen.findByText('Closing', OUTSIDE_ARTWORK)).toBeVisible();
    expect(performedActions(recorded)).toEqual([{ action: 'album-detail.list.retry' }]);
  });

  it('[discover.library.retry] keeps the page when the library list fails and offers a retry', async () => {
    let attempts = 0;
    const recorded = recordingTelemetry();
    const ports = portsResolving(ALBUM, {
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

    await user.click(await screen.findByRole('button', { name: 'Try again' }));

    expect(await screen.findByText('2 songs in your library')).toBeVisible();
    expect(performedActions(recorded)).toEqual([{ action: 'discover.library.retry' }]);
  });

  it('[album-detail.load.retry] keeps the page and offers a retry when finding the album fails', async () => {
    let attempts = 0;
    const recorded = recordingTelemetry();
    const ports = portsResolving(ALBUM, {
      search: {
        search: () => {
          attempts += 1;
          return attempts === 1
            ? Promise.reject(new Error('down'))
            : Promise.resolve(pageOf({ results: [ALBUM] }));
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
    const FIRST = hitOf({ title: 'Opening', identityKey: 'k1' });
    const SECOND = hitOf({
      title: 'Closing',
      identityKey: 'k2',
      sources: [{ provider: 'deezer', externalId: '12' }],
    });

    function withTracks(addTrack: SearchPorts['library']['addTrack']) {
      return portsResolving(ALBUM, {
        detail: {
          albumTracks: () => Promise.resolve(hitListOf([FIRST, SECOND, OWNED_TRACK])),
        },
        library: { addTrack },
      });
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
      renderDetail(
        PATH,
        portsResolving(ALBUM, {
          detail: { albumTracks: () => Promise.resolve(hitListOf([OWNED_TRACK])) },
        }),
      );
      await screen.findByText('Opening', OUTSIDE_ARTWORK);

      expect(screen.queryByRole('button', { name: SAVE_ALL })).not.toBeInTheDocument();
      expect(
        screen.queryByRole('button', { name: 'Save 1 song to your library' }),
      ).not.toBeInTheDocument();
    });
  });

  it('shows the MusicBrainz year when it differs, and the Deezer collaborators', async () => {
    renderDetail(
      PATH,
      portsResolving(ALBUM, {
        detail: {
          releaseFacts: () => Promise.resolve(releaseFactsOf({ year: 2019 })),
          credits: () =>
            Promise.resolve(
              creditsOf({ featuredArtists: [{ name: 'Bo Guest', role: 'featured' }] }),
            ),
        },
      }),
    );

    expect(await screen.findByText('Released 2019')).toBeVisible();
    expect(screen.getByText('Album · Ada Artist feat. Bo Guest')).toBeVisible();
  });
});

describe('the events the album page sends', () => {
  it('reports the album tracks it shows', async () => {
    const { telemetry, events } = recordingTelemetry();
    renderDetail(
      PATH,
      portsResolving(ALBUM, {
        detail: {
          albumTracks: () => Promise.resolve(hitListOf([OWNED_TRACK, OTHER_TRACK])),
        },
      }),
      telemetry,
    );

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
