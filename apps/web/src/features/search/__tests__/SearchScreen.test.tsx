import { portsWith, renderSearch, scriptedSearch } from '@features/search/__tests__/searchHarness';
import type { HistoryEntry, Suggestion } from '@features/search/core/searchQuery';
import { ApiError } from '@shared/failure';
import { expectAccessible } from '@testing/axe';
import { deferred } from '@testing/fakeAuthSource';
import { hitOf, pageOf } from '@testing/searchFakes';
import { performedActions, recordingTelemetry, typesOf } from '@testing/telemetryFakes';
import { act, fireEvent, screen, waitFor } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';

const DEBOUNCE_MS = 300;
const HALF_DEBOUNCE_MS = 150;
const PAST_DEBOUNCE_MS = 600;
const SUGGEST_DEBOUNCE_MS = 120;
const WITHIN_SUGGEST_DEBOUNCE_MS = 60;
const THREE_KEYS = 'abc';
const ADDRESS_WORDS = 40;
const SERVER_ERROR = 503;
const MAX_QUERY_WORDS = 32;
const SECOND_ATTEMPT = 2;
const BAND_OPTION = /first light band/;
const NO_HISTORY_TEXT = /Nothing searched yet/;
const NO_HISTORY: readonly HistoryEntry[] = [];

const HISTORY: readonly HistoryEntry[] = [
  { query: 'first light', executedAt: '2026-12-01T10:00:00Z' },
  { query: 'dawn', executedAt: '2026-12-01T09:00:00Z' },
];

const SUGGESTIONS: readonly Suggestion[] = [
  { text: 'first light', kind: 'track' },
  { text: 'first light band', kind: 'artist' },
];

function searchInput(): HTMLElement {
  return screen.getByRole('combobox', { name: 'Search for songs, albums and artists' });
}

async function expectLocation(path: string): Promise<void> {
  await waitFor(() => {
    expect(screen.getByTestId('location').textContent).toBe(path);
  });
}

function location(): string | null {
  return screen.getByTestId('location').textContent;
}

function typeText(text: string): void {
  fireEvent.focus(searchInput());
  fireEvent.change(searchInput(), { target: { value: text } });
}

function press(key: string): void {
  fireEvent.keyDown(searchInput(), { key });
}

async function settleSuggestions(): Promise<void> {
  await act(() => vi.advanceTimersByTimeAsync(SUGGEST_DEBOUNCE_MS));
  await act(() => vi.advanceTimersByTimeAsync(1));
}

describe('the search box', () => {
  afterEach(() => {
    vi.useRealTimers();
  });

  it('a11y: the search results have no axe violations', async () => {
    const album = hitOf({
      kind: 'album',
      title: 'Dawn',
      subtitle: 'Ada Artist',
      identityKey: 'album-key-1',
      sources: [{ provider: 'deezer', externalId: '200' }],
      trackCount: 3,
      year: 1999,
    });
    const artist = hitOf({
      kind: 'artist',
      title: 'Ada Artist',
      subtitle: null,
      identityKey: 'artist-key-1',
      sources: [{ provider: 'deezer', externalId: '300' }],
    });
    const script = scriptedSearch([pageOf({ results: [hitOf(), album, artist], total: 3 })]);
    renderSearch(portsWith({ search: script.search }), '/search?q=first+light');
    await screen.findByRole('link', { name: 'First Light' });
    await screen.findByRole('link', { name: 'Dawn' });

    await expectAccessible();
  });

  it('exposes the search box inside the search landmark element', () => {
    renderSearch(portsWith({ search: scriptedSearch([pageOf({ results: [] })]).search }));

    expect(searchInput().closest('search')).not.toBeNull();
  });

  it('tidies the query in the address before it searches, as it tidies a typed one', async () => {
    const words = Array.from({ length: ADDRESS_WORDS }, (_, index) => `w${String(index)}`);
    const script = scriptedSearch([pageOf({ results: [] })]);
    renderSearch(
      portsWith({ search: script.search }),
      `/search?q=${encodeURIComponent(`  ${words.join('   ')}  `)}`,
    );

    await waitFor(() => {
      expect(script.queries).toHaveLength(1);
    });
    expect(script.queries[0]).toBe(words.slice(0, MAX_QUERY_WORDS).join(' '));
  });

  it('commits one search after the person stops typing, and records nothing', async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    const script = scriptedSearch([pageOf({ results: [hitOf()] })]);
    const recorded: string[] = [];
    const user = renderSearch(
      portsWith({
        search: script.search,
        recordHistory: (query) => {
          recorded.push(query);
          return Promise.resolve();
        },
      }),
    );

    await user.type(searchInput(), THREE_KEYS);
    await vi.advanceTimersByTimeAsync(HALF_DEBOUNCE_MS);
    expect(script.queries).toEqual([]);
    await vi.advanceTimersByTimeAsync(DEBOUNCE_MS);

    await waitFor(() => {
      expect(script.queries).toEqual([THREE_KEYS]);
    });
    await expectLocation('/search?q=abc');
    expect(recorded).toEqual([]);
  });

  it('searches at once on Enter and records the search in the history', async () => {
    const script = scriptedSearch([pageOf({ results: [hitOf()] })]);
    const recorded: string[] = [];
    const user = renderSearch(
      portsWith({
        search: script.search,
        recordHistory: (query) => {
          recorded.push(query);
          return Promise.resolve();
        },
      }),
    );

    await user.type(searchInput(), '  first   light {enter}');

    await waitFor(() => {
      expect(recorded).toEqual(['first light']);
    });
    await expectLocation('/search?q=first+light');
    expect(await screen.findByRole('link', { name: 'First Light' })).toBeInTheDocument();
  });

  it('asks for two characters and does not search for one', async () => {
    const script = scriptedSearch([pageOf()]);
    const user = renderSearch(portsWith({ search: script.search }));

    await user.type(searchInput(), 'a{enter}');

    expect(screen.getByText('Type at least 2 characters to search.')).toBeInTheDocument();
    await expectLocation('/search');
    expect(script.queries).toEqual([]);
  });

  it('offers suggestions, and picking one searches it and records it', async () => {
    vi.useFakeTimers();
    const script = scriptedSearch([pageOf({ results: [hitOf()] })]);
    const recorded: string[] = [];
    renderSearch(
      portsWith({
        search: script.search,
        suggest: () => Promise.resolve(SUGGESTIONS),
        recordHistory: (query) => {
          recorded.push(query);
          return Promise.resolve();
        },
      }),
    );

    typeText('first');
    await settleSuggestions();
    fireEvent.click(screen.getByRole('option', { name: BAND_OPTION }));
    await act(() => vi.advanceTimersByTimeAsync(0));

    expect(location()).toBe('/search?q=first+light+band');
    expect(recorded).toEqual(['first light band']);
    expect(searchInput()).toHaveValue('first light band');
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument();
  });

  it('keeps a picked suggestion when the debounce of the text typed before it settles after the pick', async () => {
    vi.useFakeTimers();
    renderSearch(
      portsWith({
        suggest: () => Promise.resolve(SUGGESTIONS),
        searchUnreleased: () => Promise.resolve([]),
      }),
    );

    typeText('first');
    await settleSuggestions();
    const option = screen.getByRole('option', { name: BAND_OPTION });
    vi.advanceTimersByTime(DEBOUNCE_MS - SUGGEST_DEBOUNCE_MS - 1);
    fireEvent.click(option);
    await act(() => vi.advanceTimersByTimeAsync(PAST_DEBOUNCE_MS));

    expect(location()).toBe('/search?q=first+light+band');
  });

  it('moves through suggestions with the arrow keys, picks with Enter and closes with Escape', async () => {
    vi.useFakeTimers();
    renderSearch(
      portsWith({
        suggest: () => Promise.resolve(SUGGESTIONS),
        searchUnreleased: () => Promise.resolve([]),
      }),
    );
    typeText('first');
    await settleSuggestions();
    expect(screen.getByRole('listbox')).toBeInTheDocument();
    expect(searchInput()).toHaveAttribute('aria-expanded', 'true');

    press('ArrowDown');
    press('ArrowDown');
    const second = screen.getByRole('option', { name: BAND_OPTION });
    expect(second).toHaveAttribute('aria-selected', 'true');
    expect(searchInput()).toHaveAttribute('aria-activedescendant', second.id);

    press('Escape');
    expect(screen.queryByRole('listbox')).not.toBeInTheDocument();
    expect(searchInput()).toHaveAttribute('aria-expanded', 'false');

    press('ArrowDown');
    press('ArrowUp');
    press('Enter');
    expect(location()).toBe('/search?q=first+light+band');
  });

  it('[discover.query.clear] clears the box and goes back to the recent searches', async () => {
    const recorded = recordingTelemetry();
    const user = renderSearch(
      portsWith({ listHistory: () => Promise.resolve(HISTORY) }),
      '/search?q=dawn',
      recorded.telemetry,
    );
    expect(searchInput()).toHaveValue('dawn');

    await user.click(screen.getByRole('button', { name: 'Clear' }));

    expect(performedActions(recorded)).toContainEqual({ action: 'discover.query.clear' });
    expect(searchInput()).toHaveValue('');
    await expectLocation('/search');
    expect(await screen.findByRole('heading', { name: 'Recent searches' })).toBeInTheDocument();
  });
});

describe('the recent searches', () => {
  it('[discover.recent.pick] lists them when nothing is searched, and a tap searches again', async () => {
    const recorded: string[] = [];
    const user = renderSearch(
      portsWith({
        listHistory: () => Promise.resolve(HISTORY),
        recordHistory: (query) => {
          recorded.push(query);
          return Promise.resolve();
        },
      }),
    );

    await user.click(await screen.findByRole('button', { name: 'dawn' }));

    await expectLocation('/search?q=dawn');
    expect(recorded).toEqual(['dawn']);
  });

  it('says what to do when there is no history', async () => {
    renderSearch(portsWith({}));

    expect(await screen.findByText(NO_HISTORY_TEXT)).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Clear history' })).not.toBeInTheDocument();
  });

  it('[discover.recent.clear] empties at once on clear, before the server answers', async () => {
    const reply = deferred<undefined>();
    let cleared = 0;
    const user = renderSearch(
      portsWith({
        listHistory: () => Promise.resolve(HISTORY),
        clearHistory: async () => {
          cleared += 1;
          await reply.promise;
        },
      }),
    );

    await user.click(await screen.findByRole('button', { name: 'Clear history' }));

    expect(await screen.findByText(NO_HISTORY_TEXT)).toBeInTheDocument();
    expect(cleared).toBe(1);
    reply.resolve(undefined);
  });

  it('puts the history back and says what failed when the clear fails, then clears on retry', async () => {
    let attempts = 0;
    const user = renderSearch(
      portsWith({
        listHistory: () => Promise.resolve(attempts < SECOND_ATTEMPT ? HISTORY : NO_HISTORY),
        clearHistory: () => {
          attempts += 1;
          return attempts === 1 ? Promise.reject(new Error('down')) : Promise.resolve();
        },
      }),
    );
    await user.click(await screen.findByRole('button', { name: 'Clear history' }));

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't clear history.");
    expect(await screen.findByRole('button', { name: 'dawn' })).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Clear history' }));
    expect(await screen.findByText(NO_HISTORY_TEXT)).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('[discover.recent.retry] says the history could not load and loads it again on request', async () => {
    let attempts = 0;
    const recorded = recordingTelemetry();
    const user = renderSearch(
      portsWith({
        listHistory: () => {
          attempts += 1;
          return attempts === 1 ? Promise.reject(new Error('down')) : Promise.resolve(HISTORY);
        },
      }),
      undefined,
      recorded.telemetry,
    );

    expect(await screen.findByRole('alert')).toHaveTextContent(
      "Couldn't load your recent searches",
    );
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('button', { name: 'first light' })).toBeInTheDocument();
    expect(performedActions(recorded)).toContainEqual({ action: 'discover.recent.retry' });
  });
});

describe('the events a search action sends', () => {
  it('[discover.query.submit] sends search_submitted once when a query is submitted', async () => {
    const { telemetry, events } = recordingTelemetry();
    const user = renderSearch(
      portsWith({ search: () => Promise.resolve(pageOf({ results: [hitOf()] })) }),
      '/search',
      telemetry,
    );

    await user.type(
      screen.getByRole('combobox', { name: 'Search for songs, albums and artists' }),
      'first light{enter}',
    );

    await waitFor(() => {
      expect(typesOf(events)).toEqual(['search_submitted']);
    });
    expect(events[0]).not.toHaveProperty('payload.query');
  });

  it('[discover.suggestion.pick] sends suggestion_picked with the position of the suggestion', async () => {
    const { telemetry, events } = recordingTelemetry();
    const user = renderSearch(
      portsWith({
        search: () => Promise.resolve(pageOf({ results: [hitOf()] })),
        suggest: () =>
          Promise.resolve([
            { text: 'first light', kind: 'track' },
            { text: 'first light band', kind: 'artist' },
          ]),
      }),
      '/search',
      telemetry,
    );

    await user.type(
      screen.getByRole('combobox', { name: 'Search for songs, albums and artists' }),
      'first',
    );
    await waitFor(() => {
      expect(typesOf(events)).toContain('suggestions_shown');
    });
    await user.click(screen.getByRole('option', { name: BAND_OPTION }));

    await waitFor(() => {
      expect(typesOf(events)).toEqual(
        expect.arrayContaining(['suggest_requested', 'suggestions_shown', 'suggestion_picked']),
      );
    });
  });

  it.each([
    ['longer', 'fir', 'first'],
    ['shorter', 'first', 'firs'],
  ])(
    'sends suggestion_picked for a pick from the list of the earlier query within its debounce, typed %s',
    async (_case, shown, typed) => {
      vi.useFakeTimers();
      const { telemetry, events } = recordingTelemetry();
      renderSearch(
        portsWith({
          suggest: () => Promise.resolve(SUGGESTIONS),
          searchUnreleased: () => Promise.resolve([]),
        }),
        '/search',
        telemetry,
      );
      typeText(shown);
      await settleSuggestions();
      typeText(typed);
      await act(() => vi.advanceTimersByTimeAsync(WITHIN_SUGGEST_DEBOUNCE_MS));

      fireEvent.click(screen.getByRole('option', { name: BAND_OPTION }));
      await act(() => vi.advanceTimersByTimeAsync(0));
      vi.useRealTimers();

      expect(typesOf(events)).toContain('suggestion_picked');
    },
  );
});

describe('the start page search', () => {
  const SEARCH_LABEL = 'Search for songs, albums and artists';

  it('[discover.query.submit] sends search_submitted, records the search and opens the results', async () => {
    const { telemetry, events } = recordingTelemetry();
    const user = renderSearch(portsWith({}), '/', telemetry);

    await user.type(screen.getByRole('combobox', { name: SEARCH_LABEL }), 'first light{enter}');

    expect(await screen.findByTestId('location')).toHaveTextContent('/search?q=first+light');
    expect(typesOf(events)).toEqual(['search_submitted']);
  });

  it('[discover.suggestion.pick] sends suggestion_picked and opens the picked search', async () => {
    const { telemetry, events } = recordingTelemetry();
    const user = renderSearch(
      portsWith({ suggest: () => Promise.resolve(SUGGESTIONS) }),
      '/',
      telemetry,
    );

    await user.type(screen.getByRole('combobox', { name: SEARCH_LABEL }), 'first');
    await user.click(await screen.findByRole('option', { name: BAND_OPTION }));

    expect(await screen.findByTestId('location')).toHaveTextContent('/search?q=first+light+band');
    expect(typesOf(events)).toEqual(
      expect.arrayContaining(['suggest_requested', 'suggestions_shown', 'suggestion_picked']),
    );
  });

  it('reports a suggestion call that failed', async () => {
    const { telemetry, events } = recordingTelemetry();
    const user = renderSearch(
      portsWith({ suggest: () => Promise.reject(new ApiError(SERVER_ERROR, 'down', undefined)) }),
      '/',
      telemetry,
    );

    await user.type(screen.getByRole('combobox', { name: SEARCH_LABEL }), 'first');

    await waitFor(() => {
      expect(events).toContainEqual({
        type: 'search_failed',
        payload: { source: 'suggest', status: SERVER_ERROR },
      });
    });
  });

  it('says a query is too short and sends nothing', async () => {
    const { telemetry, events } = recordingTelemetry();
    const user = renderSearch(portsWith({}), '/', telemetry);

    await user.type(screen.getByRole('combobox', { name: SEARCH_LABEL }), 'a{enter}');

    expect(screen.getByText('Type at least 2 characters to search.')).toBeInTheDocument();
    expect(screen.queryByTestId('location')).not.toBeInTheDocument();
    expect(typesOf(events)).toEqual([]);
  });
});
