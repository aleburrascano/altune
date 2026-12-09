import { parseJson, recordedRequests } from '@testing/typedDoubles';
import { flatStyle, propOf, styleOf } from '@testing/nodeProps';
import { TestPlaybackPorts } from '@testing/fakes/playback/TestPlaybackPorts';
import { testDetailAcquisition } from '@testing/fakes/download/testAcquisition';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';
import { MAX_QUERY_LENGTH } from '@features/search/core/searchPaging';
import type { DiscoveryResult } from '@shared/catalog';
import { darkTheme, spacing } from '@shared/ui';
import { discoveryResultFactory } from '@testing/factories';

import { httpDetailPort } from '@testing/testApi';
import { DetailProvider } from '@features/search/view/DetailProvider';
import { UnreleasedAllScreen } from '@features/search/view/ArtistUnreleasedAll';
import {
  createPlaybackWrapper,
  createTestQueryClient,
  idlePlayback,
  signInTestUser,
} from '@testing/queryHarness';

import { handoffFor } from '@features/search/__tests__/screenHandoff';
import { recordingNavigator } from '@features/search/__tests__/recordingNavigator';
import { EVENT_ROUTES, isEventPath } from '@testing/eventRoutes';
import { detailPlaylistSheet } from '@testing/fakes/mobile/playlistBridges';

const { __http } = require('@testing/doubles/fetch.js');

const UNRELEASED_PATH = '/v1/discovery/artists/spotify/artist-1/unreleased';
const UNRELEASED = `GET ${UNRELEASED_PATH}`;
const EVENTS = EVENT_ROUTES;
const TRACK_COUNT = 25;
const GENIUS_ID_BASE = 9000;
const OFF_STREAMING_ID = 9101;
const ON_STREAMING_ID = 9102;
const OTHER_OFF_STREAMING_ID = 9103;
const OTHER_ON_STREAMING_ID = 9104;
const ROW_TEST_ID = /^detail-unreleased-\d+$/;
const PHONE_WIDTH = 375;
const NARROW_PHONE_WIDTH = 300;
const PHONE_HEIGHT = 700;
const PHONE_COLUMNS = 2;

const ARTIST: DiscoveryResult = discoveryResultFactory.build({
  kind: 'artist',
  title: 'Full List Artist',
  subtitle: null,
  image_url: null,
  confidence: 'high',
  sources: [{ provider: 'spotify', external_id: 'artist-1', url: 'https://s.example/1' }],
  extras: {},
});

function genius(index: number, offStreaming: boolean) {
  return {
    genius_id: index,
    identity_key: `full list entry ${index}|full list artist`,
    title: `Full list entry ${index}`,
    cover_url: null,
    genius_url: `https://genius.com/full-list-entry-${index}-lyrics`,
    release_date: null,
    has_media: true,
    audio_links: [],
    off_streaming: offStreaming,
    extras: {},
  };
}

const LINK = { provider: 'soundcloud', external_id: 'sc-1', url: 'https://sc.example/1' };
const NO_LINKS: (typeof LINK)[] = [];
const ENTRY_TITLE = /^Full list entry/;
const LOW_ID = 9201;
const HIGH_ID = 9202;
const NO_LINK_ID = 9203;
const LOW_RANK = 1;
const HIGH_RANK = 5;
const PENDING_ID = 9301;

function ranked(index: number, rank: number, isPlayable: boolean) {
  const audio_links = isPlayable ? [LINK] : NO_LINKS;
  return { ...genius(index, true), quality_rank: rank, audio_links };
}

function shownTitles(): string[] {
  return screen.getAllByText(ENTRY_TITLE).map((node) => String(node.props.children));
}

function recordedActions(): unknown[] {
  return recordedRequests<{ path: string; body: string }>()
    .filter((request) => isEventPath(request.path))
    .map((request) => parseJson<{ type: string; payload: { action: unknown } }>(request.body))
    .filter((event) => event.type === 'user_action')
    .map((event) => event.payload.action);
}

function pick(testID: string): void {
  fireEvent.press(screen.getByTestId(testID));
}

function renderScreen(where?: string) {
  const Base = createPlaybackWrapper(createTestQueryClient({ mutations: true }), idlePlayback);
  return render(
    <Base>
      <TestPlaybackPorts playback={idlePlayback}>
        <DetailProvider
          acquisition={testDetailAcquisition}
          playlistSheet={detailPlaylistSheet}
          port={httpDetailPort}
        >
          <UnreleasedAllScreen
            handoff={handoffFor(ARTIST, '/discover/unreleased')}
            navigator={recordingNavigator()}
            where={where}
          />
        </DetailProvider>
      </TestPlaybackPorts>
    </Base>,
  );
}

beforeEach(async () => {
  await signInTestUser();
});

function firstCardRow() {
  const [first] = screen.getAllByTestId(ROW_TEST_ID);
  let node = first?.parent ?? null;
  while (node && styleOf(node).flexDirection !== 'row') node = node.parent;
  return node;
}

function cardsInFirstRow(): number {
  return firstCardRow()?.children.length ?? 1;
}

async function renderCardsAtWidth(width: number): Promise<void> {
  const items = Array.from({ length: TRACK_COUNT }, (_, i) => genius(GENIUS_ID_BASE + i, true));
  __http.reply(UNRELEASED, { status: 200, json: { items } });
  renderScreen();

  await waitFor(() => expect(screen.getAllByTestId(ROW_TEST_ID).length).toBeGreaterThan(0));
  fireEvent(screen.getByTestId('detail-unreleased-all-measure'), 'layout', {
    nativeEvent: { layout: { width, height: PHONE_HEIGHT } },
  });
}

describe('UnreleasedAllScreen', () => {
  it('gives the list every one of an artist with 25 tracks', async () => {
    const items = Array.from({ length: TRACK_COUNT }, (_, i) => genius(GENIUS_ID_BASE + i, true));
    __http.reply(UNRELEASED, { status: 200, json: { items } });
    renderScreen();

    await waitFor(() => expect(screen.getAllByTestId(ROW_TEST_ID).length).toBeGreaterThan(0));
    const list = screen.getByTestId('detail-unreleased-all-list');
    expect(list.props.data).toHaveLength(TRACK_COUNT);
    expect(list.props.horizontal).toBeFalsy();
  });

  it('lays the cards out in a grid that fits the screen width, not one per row', async () => {
    await renderCardsAtWidth(PHONE_WIDTH);

    await waitFor(() => expect(cardsInFirstRow()).toBe(PHONE_COLUMNS));
  });

  it('spaces the cards in a row by the standard gap', async () => {
    await renderCardsAtWidth(PHONE_WIDTH);

    await waitFor(() => expect(cardsInFirstRow()).toBe(PHONE_COLUMNS));
    const row = firstCardRow();
    expect(row ? styleOf(row).gap : undefined).toBe(spacing.md);
  });

  it('puts one card per row when the screen is too narrow for two', async () => {
    await renderCardsAtWidth(NARROW_PHONE_WIDTH);

    await waitFor(() => expect(cardsInFirstRow()).toBe(1));
  });

  it('paints the screen with the theme canvas so the titles are readable', () => {
    __http.reply(UNRELEASED, { status: 200, json: { items: [] } });
    renderScreen();

    const style = flatStyle(propOf(screen.getByTestId('detail-unreleased-all'), 'style'));
    expect(style.backgroundColor).toBe(darkTheme.color.canvas);
  });

  it('shows the rail first chip group when no where param is given', async () => {
    const items = [genius(OFF_STREAMING_ID, true), genius(ON_STREAMING_ID, false)];
    __http.reply(UNRELEASED, { status: 200, json: { items } });
    renderScreen();

    expect(await screen.findByText(`Full list entry ${OFF_STREAMING_ID}`)).toBeTruthy();
    expect(screen.queryByText(`Full list entry ${ON_STREAMING_ID}`)).toBeNull();
  });

  it('shows the other group when the where param asks for it', async () => {
    const items = [genius(OTHER_OFF_STREAMING_ID, true), genius(OTHER_ON_STREAMING_ID, false)];
    __http.reply(UNRELEASED, { status: 200, json: { items } });
    renderScreen('unreleased');

    expect(await screen.findByText(`Full list entry ${OTHER_ON_STREAMING_ID}`)).toBeTruthy();
    expect(screen.queryByText(`Full list entry ${OTHER_OFF_STREAMING_ID}`)).toBeNull();
  });

  describe('sort and filters', () => {
    beforeEach(() => {
      __http.reply(EVENTS, { status: 204 });
    });

    it('reorders by Best quality, narrows to Playable, and logs both picks', async () => {
      const items = [
        ranked(LOW_ID, LOW_RANK, true),
        ranked(HIGH_ID, HIGH_RANK, true),
        ranked(NO_LINK_ID, HIGH_RANK + 1, false),
      ];
      __http.reply(UNRELEASED, { status: 200, json: { items } });
      renderScreen();
      await screen.findByText(`Full list entry ${LOW_ID}`);

      pick('detail-unreleased-sort');
      pick('detail-unreleased-sort-best_quality');
      pick('detail-unreleased-all-what-playable');

      const titles = [`Full list entry ${HIGH_ID}`, `Full list entry ${LOW_ID}`];
      expect(shownTitles()).toEqual(titles);
      await waitFor(() =>
        expect(recordedActions()).toEqual(
          expect.arrayContaining([
            'search.detail.unreleased.sort.best_quality',
            'search.detail.unreleased.filter.playable',
          ]),
        ),
      );
    });

    it('says no playable tracks when Playable leaves nothing', async () => {
      __http.reply(UNRELEASED, { status: 200, json: { items: [ranked(NO_LINK_ID, 0, false)] } });
      renderScreen();
      await screen.findByText(`Full list entry ${NO_LINK_ID}`);

      pick('detail-unreleased-all-what-playable');

      expect(screen.getByText('No playable tracks for this artist')).toBeTruthy();
    });

    it('shows the list with a Still finding more footer while pending, not a skeleton', async () => {
      const json = { items: [genius(PENDING_ID, true)], pending: true };
      __http.reply(UNRELEASED, { status: 200, json });
      renderScreen();

      expect(await screen.findByText(`Full list entry ${PENDING_ID}`)).toBeTruthy();
      expect(screen.getByText('Still finding more')).toBeTruthy();
      expect(screen.queryByTestId('detail-discography-skeleton')).toBeNull();
    });
  });

  describe('search box', () => {
    const SEARCH_INPUT = 'detail-unreleased-all-search';
    const DEBOUNCE_MS = 250;
    const MATCH_ID = 9401;

    interface SentRequest {
      path: string;
      query: string;
    }

    function queriesSent(): (string | null)[] {
      return recordedRequests<SentRequest>()
        .filter((request) => request.path === UNRELEASED_PATH)
        .map((request) => new URLSearchParams(request.query).get('q'));
    }

    async function renderWithFullList() {
      const items = Array.from({ length: TRACK_COUNT }, (_, i) => genius(GENIUS_ID_BASE + i, true));
      __http.replyOnce(UNRELEASED, { status: 200, json: { items } });
      renderScreen();
      await screen.findByText(`Full list entry ${GENIUS_ID_BASE}`);
    }

    function type(text: string): void {
      fireEvent.changeText(screen.getByTestId(SEARCH_INPUT), text);
    }

    it('sits above the controls and the grid', async () => {
      await renderWithFullList();

      expect(screen.getByTestId(SEARCH_INPUT)).toBeTruthy();
      expect(screen.getByTestId('detail-unreleased-all-list')).toBeTruthy();
    });

    it('sends the typed text to the server once typing pauses, and shows the server answer', async () => {
      await renderWithFullList();
      __http.reply(UNRELEASED, { status: 200, json: { items: [genius(MATCH_ID, true)] } });
      jest.useFakeTimers();
      try {
        type('  zz  ');
        act(() => {
          jest.advanceTimersByTime(DEBOUNCE_MS - 1);
        });
        expect(queriesSent()).toEqual([null]);
        act(() => {
          jest.advanceTimersByTime(1);
        });
      } finally {
        jest.useRealTimers();
      }

      expect(await screen.findByText(`Full list entry ${MATCH_ID}`)).toBeTruthy();
      expect(queriesSent()).toEqual([null, 'zz']);
      expect(screen.queryByText(`Full list entry ${GENIUS_ID_BASE}`)).toBeNull();
    });

    it('says no matches when the server finds none, and keeps the box', async () => {
      await renderWithFullList();
      __http.reply(UNRELEASED, { status: 200, json: { items: [] } });

      type('nothing');

      expect(await screen.findByTestId('detail-unreleased-all-no-matches')).toBeTruthy();
      expect(screen.getByText('No matches for “nothing”')).toBeTruthy();
      expect(screen.getByTestId(SEARCH_INPUT)).toBeTruthy();
    });

    it('brings the whole list back, with no new request, when the box is cleared', async () => {
      await renderWithFullList();
      __http.reply(UNRELEASED, { status: 200, json: { items: [] } });
      type('nothing');
      await screen.findByTestId('detail-unreleased-all-no-matches');
      const sent = queriesSent().length;

      type('');

      expect(await screen.findByText(`Full list entry ${GENIUS_ID_BASE}`)).toBeTruthy();
      expect(screen.queryByTestId('detail-unreleased-all-no-matches')).toBeNull();
      expect(queriesSent()).toHaveLength(sent);
    });

    it('treats blank text as no search', async () => {
      await renderWithFullList();

      type('   ');
      await waitFor(() => expect(screen.getByTestId(SEARCH_INPUT).props.value).toBe('   '));

      expect(queriesSent()).toEqual([null]);
      expect(screen.getByText(`Full list entry ${GENIUS_ID_BASE}`)).toBeTruthy();
    });

    it('caps the text at the length the server accepts', async () => {
      await renderWithFullList();

      expect(screen.getByTestId(SEARCH_INPUT).props.maxLength).toBe(MAX_QUERY_LENGTH);
    });

    it('keeps the grid while searching', async () => {
      await renderWithFullList();
      __http.reply(UNRELEASED, {
        status: 200,
        json: { items: Array.from({ length: 4 }, (_, i) => genius(MATCH_ID + i, true)) },
      });

      type('entry');
      await screen.findByText(`Full list entry ${MATCH_ID}`);
      fireEvent(screen.getByTestId('detail-unreleased-all-measure'), 'layout', {
        nativeEvent: { layout: { width: PHONE_WIDTH, height: PHONE_HEIGHT } },
      });

      await waitFor(() => expect(cardsInFirstRow()).toBe(PHONE_COLUMNS));
    });
  });
});
