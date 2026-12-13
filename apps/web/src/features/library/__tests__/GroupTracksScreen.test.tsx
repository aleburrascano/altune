import { portsWith, renderLibrary } from '@features/library/__tests__/libraryHarness';
import { albumPath, artistPath } from '@features/library/core/routes';
import type { TrackRequest } from '@features/library/ports/libraryPorts';
import { ApiError } from '@shared/failure';
import { expectAccessible } from '@testing/axe';
import { albumOf, artistOf, trackOf, trackPageOf } from '@testing/libraryFakes';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const SERVER_ERROR = 500;

function recordingTracks(asked: TrackRequest[]) {
  return (request: TrackRequest) => {
    asked.push(request);
    return Promise.resolve(trackPageOf([trackOf({ title: 'First Light' })]));
  };
}

describe('the library page of an album', () => {
  it('a11y: the album library page has no axe violations', async () => {
    renderLibrary(
      portsWith({ library: { tracks: recordingTracks([]) } }),
      '/library/albums/alb-1?title=Dawn&by=Ada+Artist',
    );
    await screen.findByText('First Light');

    await expectAccessible();
  });

  it('a11y: the artist library page has no axe violations', async () => {
    renderLibrary(
      portsWith({ library: { tracks: recordingTracks([]) } }),
      '/library/artists/art-1?title=Ada+Artist',
    );
    await screen.findByText('First Light');

    await expectAccessible();
  });

  it('asks the server for the tracks of the album key in the path, with no client filtering', async () => {
    const asked: TrackRequest[] = [];
    renderLibrary(
      portsWith({ library: { tracks: recordingTracks(asked) } }),
      '/library/albums/alb%2F1?title=Dawn&by=Ada+Artist',
    );

    expect(await screen.findByText('First Light')).toBeInTheDocument();

    expect(asked[0]).toMatchObject({
      scope: { by: 'album', identityKey: 'alb/1' },
      q: '',
      sort: null,
    });
    expect(screen.getByRole('heading', { name: 'Dawn' })).toBeInTheDocument();
    expect(screen.getByText('Ada Artist · 1 song', { selector: '.meta' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Back to albums' })).toHaveAttribute(
      'href',
      '/library?view=albums',
    );
  });

  it('still works when the page was opened without the names', async () => {
    renderLibrary(portsWith({ library: { tracks: recordingTracks([]) } }), '/library/albums/alb-1');

    expect(await screen.findByText('First Light')).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Album' })).toBeInTheDocument();
  });

  it('[library-browse.tracks.retry] says what it could not load and retries', async () => {
    let calls = 0;
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: () => {
            calls += 1;
            return calls === 1
              ? Promise.reject(new ApiError(SERVER_ERROR, 'boom', undefined))
              : Promise.resolve(trackPageOf([trackOf({ title: 'First Light' })]));
          },
        },
      }),
      '/library/albums/alb-1',
      null,
      recorded.telemetry,
    );

    expect(await screen.findByRole('alert')).toHaveTextContent(
      "Couldn't load your songs. The server had a problem. Try again.",
    );
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByText('First Light')).toBeInTheDocument();
    expect(performedActions(recorded)).toEqual([{ action: 'library-browse.tracks.retry' }]);
  });

  it('says when nothing from the album is in the library', async () => {
    renderLibrary(portsWith({}), '/library/albums/alb-1?title=Dawn');

    expect(
      await screen.findByText('Nothing from this album is in your library.'),
    ).toBeInTheDocument();
  });
});

describe('the library page of an artist', () => {
  it('asks the server for the tracks of the artist key in the path', async () => {
    const asked: TrackRequest[] = [];
    renderLibrary(
      portsWith({ library: { tracks: recordingTracks(asked) } }),
      '/library/artists/art-1?title=Ada+Artist',
    );

    expect(await screen.findByText('First Light')).toBeInTheDocument();

    expect(asked[0]).toMatchObject({ scope: { by: 'artist', identityKey: 'art-1' } });
    expect(screen.getByRole('heading', { name: 'Ada Artist' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Back to artists' })).toHaveAttribute(
      'href',
      '/library?view=artists',
    );
  });

  it('says when nothing from the artist is in the library', async () => {
    renderLibrary(portsWith({}), '/library/artists/art-1?title=Ada+Artist');

    expect(
      await screen.findByText('Nothing from this artist is in your library.'),
    ).toBeInTheDocument();
  });
});

const ART = 'https://img.example.com/dawn.jpg';
const TOTAL = 10;
const FIRST_YEAR = 1999;
const OTHER_YEAR = 2001;

function groupTracks(tracks: ReturnType<typeof trackOf>[]) {
  return () => Promise.resolve(trackPageOf(tracks, { total: TOTAL }));
}

function twoTracks() {
  return groupTracks([
    trackOf({ id: 'a', title: 'First Light', year: FIRST_YEAR }),
    trackOf({ id: 'b', title: 'Dusk', year: OTHER_YEAR, artworkUrl: ART }),
  ]);
}

function headArtwork(): Element | null {
  return document.querySelector('.col-head img');
}

describe('the header of an album or artist page', () => {
  it('shows the artist, the first track year and the song count the server reports', async () => {
    renderLibrary(
      portsWith({ library: { tracks: twoTracks() } }),
      albumPath(albumOf({ year: OTHER_YEAR })),
    );

    expect(await screen.findByText('Ada Artist · 1999 · 10 songs')).toBeInTheDocument();
  });

  it('shows only the song count of an artist, with no year', async () => {
    renderLibrary(
      portsWith({ library: { tracks: twoTracks() } }),
      artistPath(artistOf({ artist: 'Ada Artist' })),
    );

    expect(await screen.findByText('10 songs', { selector: '.meta' })).toBeInTheDocument();
  });

  it('draws the artwork of the first track that has one, from the tracks the page fetched', async () => {
    renderLibrary(portsWith({ library: { tracks: twoTracks() } }), '/library/albums/alb-1');
    await screen.findByText('First Light');

    expect(headArtwork()?.getAttribute('src')).toBe(ART);
  });

  it('draws it on the artist page of a direct address too', async () => {
    renderLibrary(portsWith({ library: { tracks: twoTracks() } }), '/library/artists/art-1');
    await screen.findByText('First Light');

    expect(headArtwork()?.getAttribute('src')).toBe(ART);
  });

  it('never takes an image or a year from the query string', async () => {
    renderLibrary(
      portsWith({ library: { tracks: groupTracks([trackOf({ title: 'First Light' })]) } }),
      '/library/albums/alb-1?title=Dawn&art=https%3A%2F%2Fevil.example.com%2Fx.jpg&year=1066',
    );
    await screen.findByText('First Light');

    expect(headArtwork()).toBeNull();
    expect(screen.queryByText('1066', { exact: false })).toBeNull();
  });

  it('a11y: the album page with artwork and counts has no axe violations', async () => {
    renderLibrary(portsWith({ library: { tracks: twoTracks() } }), albumPath(albumOf()));
    await screen.findByText('First Light');

    await expectAccessible();
  });
});
