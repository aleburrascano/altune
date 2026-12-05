import { TestDiscovery } from '@features/search/__tests__/fakes';
import React from 'react';
import { isRecord } from '@shared/apiClient';
import { Dimensions, Platform } from 'react-native';
import { propOf } from '@testing/nodeProps';
import { act, fireEvent, render as renderBare, screen } from '@testing-library/react-native';

import { DiscoverBody } from '@features/search/view/DiscoverBody';
import { resultFixture } from '@features/search/__tests__/fixtures';
import type { DiscoverView } from '@features/search/core/discoverView';
import type { ResultSection } from '@shared/catalog';
import { idlePlayback } from '@testing/queryHarness';
import { setPlatformOS } from '@testing/setPlatformOS';

const NATIVE_OS = Platform.OS;

function useWebPlatform() {
  beforeEach(() => {
    setPlatformOS('web');
  });

  afterEach(() => {
    setPlatformOS(NATIVE_OS);
  });
}

function render(ui: React.ReactElement): ReturnType<typeof renderBare> {
  return renderBare(ui, {
    wrapper: ({ children }) => <TestDiscovery playback={idlePlayback}>{children}</TestDiscovery>,
  });
}

const COMPACT_WIDTH = 390;
const WIDE_WIDTH = 1440;
const BREAKPOINT_WIDTH = 1000;
const BELOW_BREAKPOINT_WIDTH = 999;
const SMALL_PHONE_WIDTH = 360;
const FIVE_COLUMNS_WIDTH = 1280;
const FOUR_COLUMNS_WIDTH = 1279;
const FULL_WIDTH_PERCENT = 100;
const SIX_COLUMNS = 6;
const SIX_COLUMN_BASIS = `${FULL_WIDTH_PERCENT / SIX_COLUMNS}%`;
const TOP_RESULT_INDEX = 9;
const SMALL_SECTION_SIZE = 2;
const MEDIUM_SECTION_SIZE = 3;
const OVERSIZED_GRID_SECTION_SIZE = 45;
const GRID_CARD_CAP = 20;
const SECOND_CARD_INDEX = 2;
const NARROW_TAP_COUNT = 4;
const TRUNCATION_PREFIX_LENGTH = 39;
const SOME_RESULTS_MISSING_TEXT = /Some results may be missing/;
const GRID_ANY_TEST_ID = /^discover-grid-/;
const TRACK_ROW_TEST_ID = /^discover-row-track-/;
const ALBUM_GRID_CARD_TEST_ID = /^discover-grid-card-album-\d+$/;
const DEVICE_WINDOW = Dimensions.get('window');

function setWindowWidth(width: number): void {
  act(() => {
    Dimensions.set({
      window: { width, height: 900, scale: 2, fontScale: 1 },
      screen: Dimensions.get('screen'),
    });
  });
}

beforeEach(() => {
  setWindowWidth(COMPACT_WIDTH);
});

afterAll(() => {
  act(() => {
    Dimensions.set({ window: DEVICE_WINDOW, screen: Dimensions.get('screen') });
  });
});

function resultsForView(view: DiscoverView): ProbeResult[] {
  if (view === 'results') return [resultFixture()];
  return [];
}

function renderBody(view: DiscoverView, resultsIncomplete: boolean) {
  const results = resultsForView(view);
  render(
    <DiscoverBody
      results={{
        view: view,
        searchData: { results, sections: [] },
        resultsIncomplete: resultsIncomplete,
        filter: 'all',
        setFilter: jest.fn(),
        onResultTap: jest.fn(),
        impression: {
          viewabilityConfig: { itemVisiblePercentThreshold: 50 },
          onViewableItemsChanged: jest.fn(),
        },
        onRetry: jest.fn(),
        onRefresh: jest.fn(),
        isRefreshing: false,
        correction: null,
        onSearchOriginal: jest.fn(),
      }}
      pagination={{
        onEndReached: jest.fn(),
        isFetchingNextPage: false,
      }}
      history={{
        items: [],
        onTap: jest.fn(),
        onClear: jest.fn(),
      }}
    />,
  );
}

describe('DiscoverBody flags a partial (degraded) search as possibly incomplete', () => {
  it('shows the incomplete-results banner over partial results', () => {
    renderBody('results', true);

    expect(screen.getByTestId('discover-results')).toBeTruthy();
    expect(screen.getByTestId('discover-incomplete-results')).toBeTruthy();
    expect(screen.getByText(SOME_RESULTS_MISSING_TEXT)).toBeTruthy();
  });

  it('renders no banner for the same results from a healthy search', () => {
    renderBody('results', false);

    expect(screen.getByTestId('discover-results')).toBeTruthy();
    expect(screen.queryByTestId('discover-incomplete-results')).toBeNull();
  });

  it('shows the banner on a partial zero-results search, so "No matches" is not taken as final', () => {
    renderBody('zero-results', true);

    expect(screen.getByTestId('discover-zero-results')).toBeTruthy();
    expect(screen.getByTestId('discover-incomplete-results')).toBeTruthy();
  });
});

describe('clear history failure', () => {
  function renderEmpty(clearHistoryFailed: boolean) {
    render(
      <DiscoverBody
        results={{
          view: 'empty-no-query',
          searchData: undefined,
          filter: 'all',
          setFilter: jest.fn(),
          onResultTap: jest.fn(),
          impression: {
            viewabilityConfig: { itemVisiblePercentThreshold: 50 },
            onViewableItemsChanged: jest.fn(),
          },
          onRetry: jest.fn(),
          onRefresh: jest.fn(),
          isRefreshing: false,
          correction: null,
          onSearchOriginal: jest.fn(),
        }}
        pagination={{
          onEndReached: jest.fn(),
          isFetchingNextPage: false,
        }}
        history={{
          items: [{ query: 'old', query_norm: 'old', executed_at: '2026-01-01T00:00:00Z' }],
          onTap: jest.fn(),
          onClear: jest.fn(),
          clearFailed: clearHistoryFailed,
        }}
      />,
    );
  }

  it('shows a message when the clear failed', () => {
    renderEmpty(true);
    expect(screen.getByTestId('discover-clear-history-error')).toBeTruthy();
  });

  it('shows no message otherwise', () => {
    renderEmpty(false);
    expect(screen.queryByTestId('discover-clear-history-error')).toBeNull();
  });
});

describe('history load failure', () => {
  function renderHistory(historyFailed: boolean, onRetryHistory = jest.fn()) {
    render(
      <DiscoverBody
        results={{
          view: 'empty-no-query',
          searchData: undefined,
          filter: 'all',
          setFilter: jest.fn(),
          onResultTap: jest.fn(),
          impression: {
            viewabilityConfig: { itemVisiblePercentThreshold: 50 },
            onViewableItemsChanged: jest.fn(),
          },
          onRetry: jest.fn(),
          onRefresh: jest.fn(),
          isRefreshing: false,
          correction: null,
          onSearchOriginal: jest.fn(),
        }}
        pagination={{
          onEndReached: jest.fn(),
          isFetchingNextPage: false,
        }}
        history={{
          items: [],
          onTap: jest.fn(),
          onClear: jest.fn(),
          failed: historyFailed,
          onRetry: onRetryHistory,
        }}
      />,
    );
  }

  it('shows the failure row instead of the empty state and retries on tap', () => {
    const onRetryHistory = jest.fn();
    renderHistory(true, onRetryHistory);
    expect(screen.getByTestId('discover-history-error')).toBeTruthy();
    expect(screen.queryByText('Search music to get started.')).toBeNull();
    fireEvent.press(screen.getByTestId('discover-history-retry'));
    expect(onRetryHistory).toHaveBeenCalledTimes(1);
  });

  it('still shows the empty state for a successful empty history', () => {
    renderHistory(false);
    expect(screen.getByText('Search music to get started.')).toBeTruthy();
    expect(screen.queryByTestId('discover-history-error')).toBeNull();
  });
});

function albumResult(index: number) {
  return resultFixture({
    kind: 'album',
    title: `Album ${index}`,
    sources: [{ provider: 'spotify', external_id: `album-${index}`, url: 'https://x' }],
  });
}

function artistResult(index: number) {
  return resultFixture({
    kind: 'artist',
    title: `Artist ${index}`,
    sources: [{ provider: 'spotify', external_id: `artist-${index}`, url: 'https://x' }],
  });
}

function blendedSections(): ResultSection[] {
  return [
    { kind: 'track', items: [resultFixture({ kind: 'track', title: 'Track 0' })], has_more: false },
    { kind: 'album', items: [albumResult(0), albumResult(1)], has_more: false },
  ];
}

function sectionsWithArtistAndEmptySection(): ResultSection[] {
  return [
    { kind: 'track', items: [resultFixture({ kind: 'track', title: 'Track 0' })], has_more: false },
    { kind: 'artist', items: [artistResult(0)], has_more: false },
    { kind: 'album', items: [], has_more: false },
  ];
}

function noTrackFirstSections(): ResultSection[] {
  return [{ kind: 'album', items: [albumResult(0)], has_more: false }];
}

function renderSearchBody(sections: ResultSection[], topResult: ReturnType<typeof resultFixture>) {
  render(
    <DiscoverBody
      results={{
        view: 'results',
        searchData: { results: [topResult], sections, top_result: topResult },
        filter: 'all',
        setFilter: jest.fn(),
        onResultTap: jest.fn(),
        impression: {
          viewabilityConfig: { itemVisiblePercentThreshold: 50 },
          onViewableItemsChanged: jest.fn(),
        },
        onRetry: jest.fn(),
        onRefresh: jest.fn(),
        isRefreshing: false,
        correction: null,
        onSearchOriginal: jest.fn(),
      }}
      pagination={{
        onEndReached: jest.fn(),
        isFetchingNextPage: false,
      }}
      history={{
        items: [],
        onTap: jest.fn(),
        onClear: jest.fn(),
      }}
    />,
  );
}

function renderBlendedBody() {
  const topResult = resultFixture({ kind: 'track', title: 'Top' });
  renderSearchBody(blendedSections(), topResult);
}

function renderArtistGridBody() {
  const topResult = resultFixture({ kind: 'track', title: 'Top' });
  renderSearchBody(sectionsWithArtistAndEmptySection(), topResult);
}

function renderNoTrackFirstBody() {
  const topResult = resultFixture({ kind: 'album', title: 'Top Album' });
  renderSearchBody(noTrackFirstSections(), topResult);
}

function flatStyle(style: unknown): Record<string, unknown>[] {
  return new Array<unknown>().concat(style).flat(Infinity).filter(isRecord);
}

function lastMatchingBorderColor(style: unknown): unknown {
  const entries = flatStyle(style).filter((entry) => entry?.borderColor !== undefined);
  return entries.length > 0 ? entries[entries.length - 1]?.borderColor : undefined;
}

function cardBorderColor(): unknown {
  return lastMatchingBorderColor(screen.getByTestId('discover-top-result-card').props.style);
}

function gridCardBorderColor(kind: string, position: number): unknown {
  return lastMatchingBorderColor(
    screen.getByTestId(`discover-grid-card-body-${kind}-${position}`).props.style,
  );
}

describe('wide layout pairs the top result with tracks and grids albums', () => {
  useWebPlatform();
  afterEach(() => {
    setWindowWidth(COMPACT_WIDTH);
  });

  it('pairs the top result beside the first tracks section and grids albums at 1440px', () => {
    setWindowWidth(WIDE_WIDTH);
    renderBlendedBody();

    expect(screen.getByTestId('discover-top-pair')).toBeTruthy();
    expect(screen.getByTestId('discover-grid-album')).toBeTruthy();
    expect(screen.queryByTestId('discover-row-album-0')).toBeNull();
  });

  it('stacks the top result above sections and keeps album rows on a compact screen', () => {
    setWindowWidth(COMPACT_WIDTH);
    renderBlendedBody();

    expect(screen.queryByTestId('discover-top-pair')).toBeNull();
    expect(screen.queryByTestId('discover-grid-album')).toBeNull();
    expect(screen.getByTestId('discover-row-album-0')).toBeTruthy();
  });

  it('rings the top result card on keyboard focus', () => {
    setWindowWidth(WIDE_WIDTH);
    renderBlendedBody();
    expect(cardBorderColor()).toBe('transparent');

    fireEvent(screen.getByTestId('discover-top-result'), 'focus');
    expect(cardBorderColor()).not.toBe('transparent');
  });

  it('rings the top result card on hover, and unrings it on hover-out and blur', () => {
    setWindowWidth(WIDE_WIDTH);
    renderBlendedBody();
    expect(cardBorderColor()).toBe('transparent');

    fireEvent(screen.getByTestId('discover-top-result'), 'hoverIn');
    expect(cardBorderColor()).not.toBe('transparent');
    fireEvent(screen.getByTestId('discover-top-result'), 'hoverOut');
    expect(cardBorderColor()).toBe('transparent');

    fireEvent(screen.getByTestId('discover-top-result'), 'focus');
    expect(cardBorderColor()).not.toBe('transparent');
    fireEvent(screen.getByTestId('discover-top-result'), 'blur');
    expect(cardBorderColor()).toBe('transparent');
  });
});

describe('wide layout grids every eligible kind and drops empty sections', () => {
  useWebPlatform();
  afterEach(() => {
    setWindowWidth(COMPACT_WIDTH);
  });

  it('grids an artist section and renders no section for an empty one, at 1440px', () => {
    setWindowWidth(WIDE_WIDTH);
    renderArtistGridBody();

    expect(screen.getByTestId('discover-grid-artist')).toBeTruthy();
    expect(screen.queryByTestId('discover-grid-album')).toBeNull();
    expect(screen.queryByTestId('discover-row-album-0')).toBeNull();
    expect(screen.queryByText('ALBUMS')).toBeNull();
  });

  it('sizes grid cards for five columns between 920 and 1080px of content width', () => {
    setWindowWidth(WIDE_WIDTH);
    renderArtistGridBody();

    fireEvent(screen.getByTestId('discover-blended-section'), 'layout', {
      nativeEvent: { layout: { x: 0, y: 0, width: 1000, height: 400 } },
    });

    const card = screen.getByTestId('discover-grid-card-artist-0');
    expect(flatStyle(card.props.style).some((entry) => entry?.flexBasis === '20%')).toBe(true);
  });

  it('uses six columns at exactly 1080px of content width, and five columns just below it', () => {
    setWindowWidth(WIDE_WIDTH);
    renderArtistGridBody();

    fireEvent(screen.getByTestId('discover-blended-section'), 'layout', {
      nativeEvent: { layout: { x: 0, y: 0, width: 1080, height: 400 } },
    });
    expect(
      flatStyle(screen.getByTestId('discover-grid-card-artist-0').props.style).some(
        (entry) => entry?.flexBasis === SIX_COLUMN_BASIS,
      ),
    ).toBe(true);

    fireEvent(screen.getByTestId('discover-blended-section'), 'layout', {
      nativeEvent: { layout: { x: 0, y: 0, width: 1079, height: 400 } },
    });
    expect(
      flatStyle(screen.getByTestId('discover-grid-card-artist-0').props.style).some(
        (entry) => entry?.flexBasis === '20%',
      ),
    ).toBe(true);
  });

  it('uses four columns just under 1280px', () => {
    setWindowWidth(FOUR_COLUMNS_WIDTH);
    renderArtistGridBody();
    expect(
      flatStyle(screen.getByTestId('discover-grid-card-artist-0').props.style).some(
        (entry) => entry?.flexBasis === '25%',
      ),
    ).toBe(true);
  });

  it('rings a grid card on hover, and unrings it on hover-out, focus, and blur', () => {
    setWindowWidth(WIDE_WIDTH);
    renderArtistGridBody();
    function card() {
      return screen.getByTestId('discover-grid-card-artist-0');
    }
    expect(gridCardBorderColor('artist', 0)).toBe('transparent');

    fireEvent(card(), 'hoverIn');
    expect(gridCardBorderColor('artist', 0)).not.toBe('transparent');
    fireEvent(card(), 'hoverOut');
    expect(gridCardBorderColor('artist', 0)).toBe('transparent');

    fireEvent(card(), 'focus');
    expect(gridCardBorderColor('artist', 0)).not.toBe('transparent');
    fireEvent(card(), 'blur');
    expect(gridCardBorderColor('artist', 0)).toBe('transparent');
  });

  it('does not pair the top result when the first section is not tracks', () => {
    setWindowWidth(WIDE_WIDTH);
    renderNoTrackFirstBody();

    expect(screen.queryByTestId('discover-top-pair')).toBeNull();
    expect(screen.getByTestId('discover-top-result')).toBeTruthy();
  });
});

describe('wide layout grid column exactness and card taps', () => {
  useWebPlatform();
  afterEach(() => {
    setWindowWidth(COMPACT_WIDTH);
  });

  it('uses five columns at exactly 920px of content width, and four columns just below it', () => {
    setWindowWidth(FIVE_COLUMNS_WIDTH);
    renderArtistGridBody();

    fireEvent(screen.getByTestId('discover-blended-section'), 'layout', {
      nativeEvent: { layout: { x: 0, y: 0, width: 920, height: 400 } },
    });
    expect(
      flatStyle(screen.getByTestId('discover-grid-card-artist-0').props.style).some(
        (entry) => entry?.flexBasis === '20%',
      ),
    ).toBe(true);

    fireEvent(screen.getByTestId('discover-blended-section'), 'layout', {
      nativeEvent: { layout: { x: 0, y: 0, width: 919, height: 400 } },
    });
    expect(
      flatStyle(screen.getByTestId('discover-grid-card-artist-0').props.style).some(
        (entry) => entry?.flexBasis === '25%',
      ),
    ).toBe(true);
  });

  it('renders artwork for a grid card and taps it through to onResultTap', () => {
    setWindowWidth(WIDE_WIDTH);
    const onResultTap = jest.fn();
    const topResult = resultFixture({ kind: 'track', title: 'Top' });
    render(
      <DiscoverBody
        results={{
          view: 'results',
          searchData: {
            results: [topResult],
            sections: sectionsWithArtistAndEmptySection(),
            top_result: topResult,
          },
          filter: 'all',
          setFilter: jest.fn(),
          onResultTap: onResultTap,
          impression: {
            viewabilityConfig: { itemVisiblePercentThreshold: 50 },
            onViewableItemsChanged: jest.fn(),
          },
          onRetry: jest.fn(),
          onRefresh: jest.fn(),
          isRefreshing: false,
          correction: null,
          onSearchOriginal: jest.fn(),
        }}
        pagination={{
          onEndReached: jest.fn(),
          isFetchingNextPage: false,
        }}
        history={{
          items: [],
          onTap: jest.fn(),
          onClear: jest.fn(),
        }}
      />,
    );

    const artistArtwork = screen
      .getAllByTestId('artwork')
      .find((node) => node.props.accessibilityLabel === 'Artist 0');
    expect(artistArtwork).toBeTruthy();

    fireEvent.press(screen.getByTestId('discover-grid-card-artist-0'));
    expect(onResultTap).toHaveBeenCalledWith(expect.objectContaining({ title: 'Artist 0' }), 0);
  });
});

type ProbeResult = ReturnType<typeof resultFixture>;

function probeLabel(kind: 'track' | 'album' | 'artist'): string {
  if (kind === 'track') return 'Track';
  if (kind === 'album') return 'Album';
  return 'Artist';
}

function probeItem(kind: 'track' | 'album' | 'artist', index: number): ProbeResult {
  const label = probeLabel(kind);
  return resultFixture({
    kind,
    title: `${label} ${index}`,
    sources: [{ provider: 'spotify', external_id: `${kind}-${index}`, url: 'https://x' }],
  });
}

function probeSection(
  kind: 'track' | 'album' | 'artist',
  count: number,
  hasMore = false,
): ResultSection {
  return {
    kind,
    items: Array.from({ length: count }, (_, i) => probeItem(kind, i)),
    has_more: hasMore,
  };
}

function probeStandardSections(): ResultSection[] {
  return [
    probeSection('track', SMALL_SECTION_SIZE),
    probeSection('album', MEDIUM_SECTION_SIZE),
    probeSection('artist', SMALL_SECTION_SIZE),
  ];
}

function probeBody(
  sections: ResultSection[],
  topResult: ProbeResult | undefined,
  onResultTap: (result: ProbeResult, position: number) => void = jest.fn(),
  filter: React.ComponentProps<typeof DiscoverBody>['results']['filter'] = 'all',
) {
  const results = topResult ? [topResult] : sections.flatMap((section) => section.items);
  return (
    <DiscoverBody
      results={{
        view: 'results',
        searchData: { results, sections, top_result: topResult },
        filter: filter,
        setFilter: jest.fn(),
        onResultTap: onResultTap,
        impression: {
          viewabilityConfig: { itemVisiblePercentThreshold: 50 },
          onViewableItemsChanged: jest.fn(),
        },
        onRetry: jest.fn(),
        onRefresh: jest.fn(),
        isRefreshing: false,
        correction: null,
        onSearchOriginal: jest.fn(),
      }}
      pagination={{
        onEndReached: jest.fn(),
        isFetchingNextPage: false,
      }}
      history={{
        items: [],
        onTap: jest.fn(),
        onClear: jest.fn(),
      }}
    />
  );
}

describe('the wide layout starts at the shared 1000px breakpoint and follows a resize', () => {
  useWebPlatform();
  afterEach(() => {
    setWindowWidth(COMPACT_WIDTH);
  });

  it('pairs the top result and grids albums and artists at exactly 1000px', () => {
    setWindowWidth(BREAKPOINT_WIDTH);
    render(probeBody(probeStandardSections(), probeItem('track', TOP_RESULT_INDEX)));

    expect(screen.getByTestId('discover-top-pair')).toBeTruthy();
    expect(screen.getByTestId('discover-grid-album')).toBeTruthy();
    expect(screen.getByTestId('discover-grid-artist')).toBeTruthy();
    expect(screen.queryByTestId('discover-row-album-0')).toBeNull();
  });

  it('uses between four and six grid columns at exactly 1000px', () => {
    setWindowWidth(BREAKPOINT_WIDTH);
    render(probeBody(probeStandardSections(), probeItem('track', TOP_RESULT_INDEX)));

    const bases = flatStyle(screen.getByTestId('discover-grid-card-album-0').props.style)
      .map((entry) => entry?.flexBasis)
      .filter((basis) => basis !== undefined);
    expect(['25%', '20%', SIX_COLUMN_BASIS]).toContain(bases[bases.length - 1]);
  });

  it('keeps album and artist rows and no pairing at 999px', () => {
    setWindowWidth(BELOW_BREAKPOINT_WIDTH);
    render(probeBody(probeStandardSections(), probeItem('track', TOP_RESULT_INDEX)));

    expect(screen.queryByTestId('discover-top-pair')).toBeNull();
    expect(screen.queryByTestId('discover-grid-album')).toBeNull();
    expect(screen.queryByTestId('discover-grid-artist')).toBeNull();
    expect(screen.getByTestId('discover-row-album-0')).toBeTruthy();
    expect(screen.getByTestId('discover-row-artist-0')).toBeTruthy();
  });

  it('keeps album and artist rows and a stacked top result at 360px', () => {
    setWindowWidth(SMALL_PHONE_WIDTH);
    render(probeBody(probeStandardSections(), probeItem('track', TOP_RESULT_INDEX)));

    expect(screen.queryByTestId('discover-top-pair')).toBeNull();
    expect(screen.getByTestId('discover-top-result')).toBeTruthy();
    expect(screen.queryByTestId(GRID_ANY_TEST_ID)).toBeNull();
    expect(screen.getByTestId('discover-row-album-2')).toBeTruthy();
    expect(screen.getByTestId('discover-row-artist-1')).toBeTruthy();
  });

  it('switches to grids when the window widens past the breakpoint and back to rows when it narrows', () => {
    setWindowWidth(BELOW_BREAKPOINT_WIDTH);
    const { rerender } = render(
      probeBody(probeStandardSections(), probeItem('track', TOP_RESULT_INDEX)),
    );
    expect(screen.queryByTestId('discover-grid-album')).toBeNull();

    setWindowWidth(BREAKPOINT_WIDTH);
    rerender(probeBody(probeStandardSections(), probeItem('track', TOP_RESULT_INDEX)));
    expect(screen.getByTestId('discover-grid-album')).toBeTruthy();
    expect(screen.getByTestId('discover-top-pair')).toBeTruthy();
    expect(screen.queryByTestId('discover-row-album-0')).toBeNull();

    setWindowWidth(BELOW_BREAKPOINT_WIDTH);
    rerender(probeBody(probeStandardSections(), probeItem('track', TOP_RESULT_INDEX)));
    expect(screen.queryByTestId('discover-grid-album')).toBeNull();
    expect(screen.queryByTestId('discover-top-pair')).toBeNull();
    expect(screen.getByTestId('discover-row-album-0')).toBeTruthy();
    expect(screen.getAllByTestId('discover-top-result')).toHaveLength(1);
  });
});

describe('the wide top result survives a search with no tracks', () => {
  useWebPlatform();
  afterEach(() => {
    setWindowWidth(COMPACT_WIDTH);
  });

  it('still shows the top result when the search has no sections at 1440px', () => {
    setWindowWidth(WIDE_WIDTH);
    render(probeBody([], probeItem('track', TOP_RESULT_INDEX)));

    expect(screen.getByTestId('discover-top-result')).toBeTruthy();
    expect(screen.getByText('Track 9')).toBeTruthy();
    expect(screen.queryByTestId('discover-top-pair')).toBeNull();
  });

  it('shows the top result once and no track rows when the tracks section is empty at 1440px', () => {
    setWindowWidth(WIDE_WIDTH);
    render(
      probeBody(
        [probeSection('track', 0), probeSection('album', SMALL_SECTION_SIZE)],
        probeItem('album', TOP_RESULT_INDEX),
      ),
    );

    expect(screen.getAllByTestId('discover-top-result')).toHaveLength(1);
    expect(screen.getByTestId('discover-grid-album')).toBeTruthy();
    expect(screen.queryByTestId(TRACK_ROW_TEST_ID)).toBeNull();
  });

  it('shows the top result and every track of the paired section exactly once at 1440px', () => {
    setWindowWidth(WIDE_WIDTH);
    render(
      probeBody(
        [probeSection('track', MEDIUM_SECTION_SIZE), probeSection('album', 1)],
        probeItem('track', TOP_RESULT_INDEX),
      ),
    );

    expect(screen.getByTestId('discover-top-pair')).toBeTruthy();
    expect(screen.getAllByText('Track 0')).toHaveLength(1);
    expect(screen.getAllByText('Track 1')).toHaveLength(1);
    expect(screen.getAllByText('Track 2')).toHaveLength(1);
    expect(screen.getAllByText('Track 9')).toHaveLength(1);
  });
});

describe('wide grids hold one card, cap many, and give way to filters', () => {
  useWebPlatform();
  afterEach(() => {
    setWindowWidth(COMPACT_WIDTH);
  });

  it('grids a single album as one card', () => {
    setWindowWidth(WIDE_WIDTH);
    render(
      probeBody(
        [probeSection('track', 1), probeSection('album', 1)],
        probeItem('track', TOP_RESULT_INDEX),
      ),
    );

    expect(screen.getAllByTestId(ALBUM_GRID_CARD_TEST_ID)).toHaveLength(1);
  });

  it('keeps the twenty-item section cap and see-all in a wide grid', () => {
    setWindowWidth(WIDE_WIDTH);
    render(
      probeBody(
        [probeSection('track', 1), probeSection('album', OVERSIZED_GRID_SECTION_SIZE, true)],
        probeItem('track', TOP_RESULT_INDEX),
      ),
    );

    expect(screen.getAllByTestId(ALBUM_GRID_CARD_TEST_ID)).toHaveLength(GRID_CARD_CAP);
    expect(screen.getByText('Album 19')).toBeTruthy();
    expect(screen.queryByText('Album 20')).toBeNull();
    expect(screen.getByTestId('discover-see-all-album')).toBeTruthy();
  });

  it('drops an empty artist section while gridding the albums after it', () => {
    setWindowWidth(WIDE_WIDTH);
    render(
      probeBody(
        [
          probeSection('track', 1),
          probeSection('artist', 0),
          probeSection('album', MEDIUM_SECTION_SIZE),
        ],
        probeItem('track', TOP_RESULT_INDEX),
      ),
    );

    expect(screen.queryByTestId('discover-grid-artist')).toBeNull();
    expect(screen.queryByText('ARTISTS')).toBeNull();
    expect(screen.getAllByTestId(ALBUM_GRID_CARD_TEST_ID)).toHaveLength(MEDIUM_SECTION_SIZE);
  });

  it('shows the filtered empty view, not a grid, when the album filter matches nothing at 1440px', () => {
    setWindowWidth(WIDE_WIDTH);
    render(
      probeBody(
        [probeSection('track', SMALL_SECTION_SIZE)],
        probeItem('track', TOP_RESULT_INDEX),
        jest.fn(),
        'album',
      ),
    );

    expect(screen.getByTestId('discover-filtered-empty')).toBeTruthy();
    expect(screen.queryByTestId(GRID_ANY_TEST_ID)).toBeNull();
  });
});

describe('wide cards keep focus and hover visible and still open on press', () => {
  useWebPlatform();
  afterEach(() => {
    setWindowWidth(COMPACT_WIDTH);
  });

  it('keeps the focus ring on a grid card after the pointer leaves it', () => {
    setWindowWidth(WIDE_WIDTH);
    render(probeBody(probeStandardSections(), probeItem('track', TOP_RESULT_INDEX)));
    const card = screen.getByTestId('discover-grid-card-album-1');

    fireEvent(card, 'focus');
    fireEvent(card, 'hoverIn');
    fireEvent(card, 'hoverOut');
    expect(gridCardBorderColor('album', 1)).not.toBe('transparent');

    fireEvent(card, 'blur');
    expect(gridCardBorderColor('album', 1)).toBe('transparent');
  });

  it('keeps the hover ring on the top result after focus leaves it while still hovered', () => {
    setWindowWidth(WIDE_WIDTH);
    render(probeBody(probeStandardSections(), probeItem('track', TOP_RESULT_INDEX)));
    const card = screen.getByTestId('discover-top-result');

    fireEvent(card, 'hoverIn');
    fireEvent(card, 'focus');
    fireEvent(card, 'blur');
    expect(cardBorderColor()).not.toBe('transparent');
  });

  it('rings only the grid card under the pointer', () => {
    setWindowWidth(WIDE_WIDTH);
    render(probeBody(probeStandardSections(), probeItem('track', TOP_RESULT_INDEX)));

    fireEvent(screen.getByTestId('discover-grid-card-album-2'), 'hoverIn');
    expect(gridCardBorderColor('album', SECOND_CARD_INDEX)).not.toBe('transparent');
    expect(gridCardBorderColor('album', 0)).toBe('transparent');
    expect(gridCardBorderColor('artist', 0)).toBe('transparent');
  });

  it('exposes grid cards and the top result as buttons, so Enter can activate them', () => {
    setWindowWidth(WIDE_WIDTH);
    render(probeBody(probeStandardSections(), probeItem('track', TOP_RESULT_INDEX)));

    function role(testID: string) {
      const node = screen.getByTestId(testID);
      return propOf(node, 'accessibilityRole') ?? propOf(node, 'role');
    }
    expect(role('discover-grid-card-album-1')).toBe('button');
    expect(role('discover-grid-card-artist-0')).toBe('button');
    expect(role('discover-top-result')).toBe('button');
  });

  it('opens the top result when pressed in the wide pair', () => {
    setWindowWidth(WIDE_WIDTH);
    const onResultTap = jest.fn();
    render(probeBody(probeStandardSections(), probeItem('track', TOP_RESULT_INDEX), onResultTap));

    fireEvent.press(screen.getByTestId('discover-top-result'));
    expect(onResultTap).toHaveBeenCalledTimes(1);
    expect(onResultTap).toHaveBeenCalledWith(
      expect.objectContaining({ title: 'Track 9' }),
      expect.any(Number),
    );
  });

  it('reports the same result and position for a press at 1440px as for the same item at 390px', () => {
    const narrowTap = jest.fn();
    setWindowWidth(COMPACT_WIDTH);
    const { unmount } = render(
      probeBody(probeStandardSections(), probeItem('track', TOP_RESULT_INDEX), narrowTap),
    );
    fireEvent.press(screen.getByTestId('discover-row-album-2'));
    fireEvent.press(screen.getByTestId('discover-row-artist-1'));
    fireEvent.press(screen.getByTestId('discover-top-result'));
    fireEvent.press(screen.getByTestId('discover-row-track-1'));
    unmount();

    const wideTap = jest.fn();
    setWindowWidth(WIDE_WIDTH);
    render(probeBody(probeStandardSections(), probeItem('track', TOP_RESULT_INDEX), wideTap));
    fireEvent.press(screen.getByTestId('discover-grid-card-album-2'));
    fireEvent.press(screen.getByTestId('discover-grid-card-artist-1'));
    fireEvent.press(screen.getByTestId('discover-top-result'));
    fireEvent.press(screen.getByTestId('discover-row-track-1'));

    expect(narrowTap).toHaveBeenCalledTimes(NARROW_TAP_COUNT);
    expect(wideTap.mock.calls).toEqual(narrowTap.mock.calls);
  });
});

describe('the wide top pair needs a top result to pair with', () => {
  useWebPlatform();
  afterEach(() => {
    setWindowWidth(COMPACT_WIDTH);
  });

  it('renders the tracks and no pair when there is no top result at 1440px', () => {
    setWindowWidth(WIDE_WIDTH);
    render(
      probeBody([probeSection('track', SMALL_SECTION_SIZE), probeSection('album', 1)], undefined),
    );

    expect(screen.queryByTestId('discover-top-pair')).toBeNull();
    expect(screen.queryByTestId('discover-top-result')).toBeNull();
    expect(screen.getByTestId('discover-row-track-0')).toBeTruthy();
    expect(screen.getByTestId('discover-row-track-1')).toBeTruthy();
    expect(screen.getByTestId('discover-grid-album')).toBeTruthy();
  });
});

describe('wide Discover is web only', () => {
  afterEach(() => {
    setWindowWidth(COMPACT_WIDTH);
  });

  it('keeps rows and no pairing at 1440px on native', () => {
    setWindowWidth(WIDE_WIDTH);
    render(probeBody(probeStandardSections(), probeItem('track', TOP_RESULT_INDEX)));

    expect(screen.queryByTestId('discover-top-pair')).toBeNull();
    expect(screen.queryByTestId('discover-grid-album')).toBeNull();
    expect(screen.queryByTestId('discover-grid-artist')).toBeNull();
    expect(screen.getByTestId('discover-row-album-0')).toBeTruthy();
    expect(screen.getByTestId('discover-row-artist-0')).toBeTruthy();
    expect(screen.getByTestId('discover-top-result')).toBeTruthy();
  });
});

describe("wide layout grid columns follow the grid's own measured width, not the window", () => {
  useWebPlatform();
  afterEach(() => {
    setWindowWidth(COMPACT_WIDTH);
  });

  it('sizes columns from a layout event reporting a narrower content width than the window', () => {
    setWindowWidth(WIDE_WIDTH);
    renderArtistGridBody();

    fireEvent(screen.getByTestId('discover-blended-section'), 'layout', {
      nativeEvent: { layout: { x: 0, y: 0, width: 900, height: 400 } },
    });

    expect(
      flatStyle(screen.getByTestId('discover-grid-card-artist-0').props.style).some(
        (entry) => entry?.flexBasis === '25%',
      ),
    ).toBe(true);
  });

  it('uses six columns once the measured content is 1080px wide or more', () => {
    setWindowWidth(WIDE_WIDTH);
    renderArtistGridBody();

    fireEvent(screen.getByTestId('discover-blended-section'), 'layout', {
      nativeEvent: { layout: { x: 0, y: 0, width: 1080, height: 400 } },
    });

    expect(
      flatStyle(screen.getByTestId('discover-grid-card-artist-0').props.style).some(
        (entry) => entry?.flexBasis === SIX_COLUMN_BASIS,
      ),
    ).toBe(true);
  });

  it('uses five columns for content between 920px and 1080px', () => {
    setWindowWidth(WIDE_WIDTH);
    renderArtistGridBody();

    fireEvent(screen.getByTestId('discover-blended-section'), 'layout', {
      nativeEvent: { layout: { x: 0, y: 0, width: 1000, height: 400 } },
    });

    expect(
      flatStyle(screen.getByTestId('discover-grid-card-artist-0').props.style).some(
        (entry) => entry?.flexBasis === '20%',
      ),
    ).toBe(true);
  });
});

describe('wide layout grid cards name their kind for assistive tech', () => {
  useWebPlatform();
  afterEach(() => {
    setWindowWidth(COMPACT_WIDTH);
  });

  it('labels a grid card with the result title and its kind', () => {
    setWindowWidth(WIDE_WIDTH);
    renderArtistGridBody();

    expect(screen.getByTestId('discover-grid-card-artist-0').props.accessibilityLabel).toBe(
      'Artist 0, Artist',
    );
  });
});

describe('recent search label', () => {
  it('cuts a long query by code point before the ellipsis', () => {
    const query = `${'a'.repeat(TRUNCATION_PREFIX_LENGTH)}😀😀`;
    render(
      <DiscoverBody
        results={{
          view: 'empty-no-query',
          searchData: undefined,
          filter: 'all',
          setFilter: jest.fn(),
          onResultTap: jest.fn(),
          impression: {
            viewabilityConfig: { itemVisiblePercentThreshold: 50 },
            onViewableItemsChanged: jest.fn(),
          },
          onRetry: jest.fn(),
          onRefresh: jest.fn(),
          isRefreshing: false,
          correction: null,
          onSearchOriginal: jest.fn(),
        }}
        pagination={{
          onEndReached: jest.fn(),
          isFetchingNextPage: false,
        }}
        history={{
          items: [{ query, query_norm: query, executed_at: '2026-01-01T00:00:00Z' }],
          onTap: jest.fn(),
          onClear: jest.fn(),
        }}
      />,
    );
    expect(screen.getByText(`${'a'.repeat(TRUNCATION_PREFIX_LENGTH)}😀…`)).toBeTruthy();
  });
});
