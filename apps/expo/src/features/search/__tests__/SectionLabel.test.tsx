import { TestDiscovery } from '@features/search/__tests__/fakes';
import React from 'react';
import { styleOf } from '@testing/nodeProps';
import { render as renderBare, screen } from '@testing-library/react-native';

import { darkTheme, spacing } from '@shared/ui';
import { BlendedSection } from '@features/search/view/BlendedSection';
import { DiscoverBody } from '@features/search/view/discover/Body';
import { TopResultCard } from '@features/search/view/TopResultCard';
import { resultFixture, rowFixture, sectionFixture } from '@features/search/__tests__/fixtures';
import type { ResultsCommonProps } from '@features/search/view/ResultsList';
import { idlePlayback } from '@testing/queryHarness';

function render(ui: React.ReactElement): ReturnType<typeof renderBare> {
  return renderBare(ui, {
    wrapper: ({ children }) => <TestDiscovery playback={idlePlayback}>{children}</TestDiscovery>,
  });
}

function commonProps(): ResultsCommonProps {
  return {
    impression: {
      viewabilityConfig: { itemVisiblePercentThreshold: 50 },
      onViewableItemsChanged: jest.fn(),
    },
    onRefresh: jest.fn(),
    isRefreshing: false,
    onEndReached: jest.fn(),
    isFetchingNextPage: false,
    correction: null,
    onSearchOriginal: jest.fn(),
  };
}

function styleOfLabel(text: string): Record<string, unknown> {
  return styleOf(screen.getByText(text));
}

function renderHistoryBody(): void {
  render(
    <DiscoverBody
      results={{
        view: 'empty-no-query',
        model: undefined,
        filter: 'all',
        setFilter: jest.fn(),
        impression: commonProps().impression,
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
        items: [{ key: 'radiohead', query: 'radiohead' }],
        onTap: jest.fn(),
        onClear: jest.fn(),
      }}
    />,
  );
}

const SECTION_LABEL_FONT_SIZE = 14;

describe('discover section headers share one small-caps idiom', () => {
  it('gives the recent-searches header the shared tracking and tertiary tone', () => {
    renderHistoryBody();

    const style = styleOfLabel('RECENT SEARCHES');

    expect(style.letterSpacing).toBe(1);
    expect(style.color).toBe(darkTheme.color.textTertiary);
    expect(style.fontSize).toBe(SECTION_LABEL_FONT_SIZE);
  });

  it('leaves the recent-searches header its own margins, which it has none of', () => {
    renderHistoryBody();

    const style = styleOfLabel('RECENT SEARCHES');

    expect(style.marginTop).toBeUndefined();
    expect(style.marginBottom).toBeUndefined();
  });

  it("keeps the top-result header's bottom margin on top of the shared tracking", () => {
    render(<TopResultCard picked={rowFixture()} />);

    const style = styleOfLabel('TOP RESULT');

    expect(style.letterSpacing).toBe(1);
    expect(style.marginBottom).toBe(spacing.md);
    expect(style.marginTop).toBeUndefined();
  });

  it("keeps a blended section header's margins on top of the shared tracking", () => {
    render(
      <BlendedSection
        sections={[
          sectionFixture({
            kind: 'album',
            items: [resultFixture({ kind: 'album' })],
            has_more: false,
          }),
        ]}
        topResult={undefined}
        onSeeAll={jest.fn()}
        common={commonProps()}
      />,
    );

    const style = styleOfLabel('ALBUMS');

    expect(style.letterSpacing).toBe(1);
    expect(style.marginTop).toBe(spacing.sm);
    expect(style.marginBottom).toBe(spacing.sm);
  });
});
