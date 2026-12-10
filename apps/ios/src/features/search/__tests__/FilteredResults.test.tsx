import { TestDiscovery } from '@features/search/__tests__/fakes';
import React from 'react';
import { render as renderBare, screen } from '@testing-library/react-native';

import { FilteredResults } from '@features/search/view/FilteredResults';
import { rowFixture } from '@features/search/__tests__/fixtures';
import type { ResultRowModel } from '@features/search/core/resultRow';
import type { SearchCorrection } from '@features/search/core/discoverView';
import type { ResultsCommonProps } from '@features/search/view/ResultsList';
import { idlePlayback } from '@testing/queryHarness';

function render(ui: React.ReactElement): ReturnType<typeof renderBare> {
  return renderBare(ui, {
    wrapper: ({ children }) => <TestDiscovery playback={idlePlayback}>{children}</TestDiscovery>,
  });
}

function commonProps(correction: SearchCorrection | null): ResultsCommonProps {
  return {
    impression: {
      viewabilityConfig: { itemVisiblePercentThreshold: 50 },
      onViewableItemsChanged: jest.fn(),
    },
    onRefresh: jest.fn(),
    isRefreshing: false,
    onEndReached: jest.fn(),
    isFetchingNextPage: false,
    correction,
    onSearchOriginal: jest.fn(),
  };
}

const misspelled: SearchCorrection = { corrected: 'radiohead', original: 'radiohed' };

function renderFiltered(items: ResultRowModel[], correction: SearchCorrection | null): void {
  render(<FilteredResults kind="track" items={items} common={commonProps(correction)} />);
}

describe('the correction banner follows the one correction value into both filtered views', () => {
  it('names the corrected and the original query above a filtered result list', () => {
    renderFiltered([rowFixture()], misspelled);

    expect(screen.getByText('radiohead')).toBeTruthy();
    expect(screen.getByLabelText('Search instead for radiohed')).toBeTruthy();
  });

  it('shows no banner above a filtered result list when no correction was applied', () => {
    renderFiltered([rowFixture()], null);

    expect(screen.queryByLabelText('Search instead for radiohed')).toBeNull();
  });

  it('names the corrected and the original query on the empty filtered view', () => {
    renderFiltered([], misspelled);

    expect(screen.getByTestId('discover-filtered-empty')).toBeTruthy();
    expect(screen.getByLabelText('Search instead for radiohed')).toBeTruthy();
  });

  it('shows no banner on the empty filtered view when no correction was applied', () => {
    renderFiltered([], null);

    expect(screen.getByTestId('discover-filtered-empty')).toBeTruthy();
    expect(screen.queryByLabelText('Search instead for radiohed')).toBeNull();
  });
});
