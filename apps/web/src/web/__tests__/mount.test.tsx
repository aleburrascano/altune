import { sseText } from '@testing/downloadFakes';
import {
  acquisitionFailedFrameFactory,
  acquisitionStartedFrameFactory,
  discoverySearchResponseFactory,
  errorBodyFactory,
  favoritesResponseFactory,
  listTracksResponseFactory,
  problemFactory,
  resultSectionFactory,
  searchHistoryResponseFactory,
  searchResultFactory,
  tokenBodyFactory,
  trackDtoFactory,
} from '@testing/factories';
import { deferred } from '@testing/fakeAuthSource';
import { memoryStorage } from '@testing/memoryStorage';
import { acceptedReply, jsonReply, scriptedFetch } from '@testing/scriptedFetch';
import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it } from 'vitest';
import { mount } from '@/web';

const ORIGIN = 'https://altune.test';
const STATUS_OK = 200;
const STATUS_BAD_REQUEST = 400;
const NOT_FOUND = 404;
const UNAVAILABLE = 503;
const TITLE = 'First Light';
const ANY_RETRY = /^Retry/;
const RETRY_PATH = '/v1/tracks/track-1/retry';

function containerInDocument(): HTMLElement {
  const container = document.createElement('div');
  document.body.append(container);
  return container;
}

describe('mount', () => {
  afterEach(() => {
    document.body.replaceChildren();
  });

  it('draws the sign-in screen when the cookie is refused, asking the page origin', async () => {
    const wire = scriptedFetch([
      jsonReply(
        STATUS_BAD_REQUEST,
        errorBodyFactory.build({ code: STATUS_BAD_REQUEST, error_code: 'refresh_token_not_found' }),
      ),
    ]);

    mount(containerInDocument(), ORIGIN, { storage: memoryStorage(), fetch: wire.fetch });

    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
    expect(wire.requests[0]?.url).toBe(`${ORIGIN}/auth/v1/token?grant_type=refresh_token`);
  });

  it('draws the shell when the cookie restores a session', async () => {
    const wire = scriptedFetch([jsonReply(STATUS_OK, tokenBodyFactory.build())]);

    mount(containerInDocument(), ORIGIN, { storage: memoryStorage(), fetch: wire.fetch });

    expect(await screen.findByRole('heading', { name: 'Search' })).toBeInTheDocument();
  });
});

const FAILED_SONG = trackDtoFactory.build({ acquisition_status: 'failed', title: TITLE });
const ONE_FAILED_SONG = listTracksResponseFactory.build({ items: [FAILED_SONG], total: 1 });
const FAILED_HIT = searchResultFactory.build({
  title: TITLE,
  extras: { owned_track_id: 'track-1', owned_acquisition_status: 'failed' },
});
const UNSAVED_HIT = searchResultFactory.build({ title: TITLE });

function replyFor(path: string, isSaved: boolean): Response {
  const hit = isSaved ? FAILED_HIT : UNSAVED_HIT;
  switch (path) {
    case '/auth/v1/token':
      return jsonReply(STATUS_OK, tokenBodyFactory.build());
    case '/v1/tracks':
      return jsonReply(STATUS_OK, isSaved ? ONE_FAILED_SONG : listTracksResponseFactory.build());
    case '/v1/playlists':
      return jsonReply(STATUS_OK, listTracksResponseFactory.build());
    case '/v1/discovery/favorites':
      return jsonReply(STATUS_OK, favoritesResponseFactory.build());
    case '/v1/discovery/search-history':
      return jsonReply(STATUS_OK, searchHistoryResponseFactory.build());
    case '/v1/discovery/search':
      return jsonReply(
        STATUS_OK,
        discoverySearchResponseFactory.build({
          results: [hit],
          sections: [resultSectionFactory.build({ items: [hit] })],
          total: 1,
        }),
      );
    default:
      return jsonReply(NOT_FOUND, problemFactory.build({ status: NOT_FOUND }));
  }
}

function openAt(path: string) {
  const retries: string[] = [];
  const answer = deferred<Response>();
  const encoder = new TextEncoder();
  let events: ReadableStreamDefaultController<Uint8Array> | null = null;
  let isSaved = true;

  function stream(): Response {
    const body = new ReadableStream<Uint8Array>({
      start: (controller) => {
        events = controller;
      },
    });
    return new Response(body, { status: STATUS_OK });
  }

  function send(text: string): void {
    if (events === null) throw new Error('the app has not opened the event stream');
    events.enqueue(encoder.encode(text));
  }

  window.history.replaceState(null, '', path);
  mount(containerInDocument(), ORIGIN, {
    storage: memoryStorage(),
    fetch: (url) => {
      const { pathname } = new URL(url);
      if (pathname === '/v1/events') return Promise.resolve(stream());
      if (pathname !== RETRY_PATH) return Promise.resolve(replyFor(pathname, isSaved));
      retries.push(pathname);
      return answer.promise;
    },
  });

  return {
    retries,
    answer,
    user: userEvent.setup(),
    songWasDeleted: () => {
      isSaved = false;
      const gone = problemFactory.build({ status: NOT_FOUND, code: 'catalog.track_not_found' });
      answer.resolve(jsonReply(NOT_FOUND, gone));
    },
    downloadFails: async () => {
      await screen.findByRole('complementary', { name: 'Main' });
      await waitFor(() => {
        send(sseText(acquisitionStartedFrameFactory.build()));
      });
      act(() => {
        send(sseText(acquisitionFailedFrameFactory.build()));
      });
    },
    downloadStarts: () => {
      send(sseText(acquisitionStartedFrameFactory.build({ id: 'evt-9' })));
    },
  };
}

type App = ReturnType<typeof openAt>;

function findDownloads(): Promise<HTMLElement> {
  const rail = within(screen.getByRole('complementary', { name: 'Main' }));
  return rail.findByRole('region', { name: '1 failed' });
}

async function retryInLibrary({ user }: App): Promise<void> {
  const main = screen.getByRole('main');
  await user.click(await within(main).findByRole('button', { name: `More actions for ${TITLE}` }));
  await user.click(await screen.findByRole('button', { name: 'Retry download' }));
}

async function searchForSong({ user }: App): Promise<void> {
  const rail = screen.getByRole('complementary', { name: 'Main' });
  await user.click(within(rail).getByRole('link', { name: 'Search' }));
  await user.type(await screen.findByRole('combobox'), 'first light{Enter}');
}

async function retryInSearch({ user }: App): Promise<void> {
  const main = screen.getByRole('main');
  await user.click(await within(main).findByRole('button', { name: `Retry saving ${TITLE}` }));
}

describe('a retry, wherever it is tapped', () => {
  afterEach(() => {
    document.body.replaceChildren();
    window.history.replaceState(null, '', '/');
  });

  it('moves the row in the downloads at once when it is tapped in the library, and then follows it', async () => {
    const app = openAt('/library?view=tracks');
    await app.downloadFails();
    const downloads = await findDownloads();
    await within(downloads).findByRole('button', { name: `Retry downloading ${TITLE}` });

    await retryInLibrary(app);

    expect(await within(downloads).findByText('Retrying…')).toBeInTheDocument();
    app.answer.resolve(acceptedReply());
    app.downloadStarts();
    expect(await within(downloads).findByText('Finding source…')).toBeInTheDocument();
  });

  it('moves the row in the downloads at once when it is tapped in the search results', async () => {
    const app = openAt('/library?view=tracks');
    await app.downloadFails();
    const downloads = await findDownloads();
    await searchForSong(app);

    await retryInSearch(app);

    expect(await within(downloads).findByText('Retrying…')).toBeInTheDocument();
  });

  it('sends one request for one song that is retried in two places', async () => {
    const app = openAt('/library?view=tracks');
    await screen.findByRole('complementary', { name: 'Main' });

    await retryInLibrary(app);
    await waitFor(() => {
      expect(app.retries).toHaveLength(1);
    });
    await searchForSong(app);
    await retryInSearch(app);
    expect(await within(screen.getByRole('main')).findByText('Saving…')).toBeInTheDocument();

    expect(app.retries).toEqual([RETRY_PATH]);
  });

  it.each([
    ['the library', retryInLibrary],
    [
      'the search results',
      async (app: App) => {
        await searchForSong(app);
        await retryInSearch(app);
      },
    ],
  ])('says the same words in %s and in the downloads when it is refused', async (_place, retry) => {
    const words = 'Downloads are paused right now. Retry later.';
    const app = openAt('/library?view=tracks');
    await app.downloadFails();
    const downloads = await findDownloads();
    app.answer.resolve(
      jsonReply(
        UNAVAILABLE,
        problemFactory.build({ status: UNAVAILABLE, code: 'acquisition.paused' }),
      ),
    );

    await retry(app);

    expect(await screen.findByText(`${TITLE}: ${words}`)).toBeInTheDocument();
    expect(await within(downloads).findByText(words)).toBeInTheDocument();
  });

  it.each([
    ['the library', retryInLibrary, 'No songs yet'],
    [
      'the search results',
      async (app: App) => {
        await searchForSong(app);
        await retryInSearch(app);
      },
      'Save',
    ],
  ])(
    'leaves no Retry in %s or the downloads for a song that is gone',
    async (_place, retry, after) => {
      const words = 'This song is no longer in your library. Save it again to get it.';
      const app = openAt('/library?view=tracks');
      await app.downloadFails();
      const downloads = await findDownloads();

      await retry(app);
      app.songWasDeleted();

      expect(await screen.findByText(`${TITLE}: ${words}`)).toBeInTheDocument();
      expect(await within(downloads).findByText(words)).toBeInTheDocument();
      expect(await within(screen.getByRole('main')).findByText(after)).toBeInTheDocument();
      expect(screen.queryByRole('button', { name: ANY_RETRY })).not.toBeInTheDocument();
    },
  );
});
