import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { ApiError } from '@shared/failure';
import type { TrackRequest } from '@features/library/ports/libraryPorts';
import { expectAccessible } from '@testing/axe';
import { trackOf, trackPageOf } from '@testing/libraryFakes';
import { portsWith, renderLibrary } from '@features/library/__tests__/libraryHarness';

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
    expect(screen.getByText('Ada Artist')).toBeInTheDocument();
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

  it('says what it could not load and retries', async () => {
    let calls = 0;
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
    );

    expect(await screen.findByRole('alert')).toHaveTextContent(
      "Couldn't load your tracks. The server had a problem. Try again.",
    );
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByText('First Light')).toBeInTheDocument();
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
