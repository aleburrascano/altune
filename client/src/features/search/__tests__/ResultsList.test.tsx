import React, { useState } from 'react';
import { Dimensions, Platform, Text } from 'react-native';
import { act, fireEvent, render, screen } from '@testing-library/react-native';

import { ResultsList, type ResultsCommonProps } from '@features/search/view/ResultsList';
import { setPlatformOS } from '@testing/setPlatformOS';

const NATIVE_OS = Platform.OS;
const COMPACT_WIDTH = 390;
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

function common(over: Partial<ResultsCommonProps>): ResultsCommonProps {
  return {
    onResultTap: jest.fn(),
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
    ...over,
  };
}

describe('next page failure', () => {
  it('shows a retry footer that calls onRetryNextPage', () => {
    const onRetryNextPage = jest.fn();
    render(
      <ResultsList
        data={[]}
        keyExtractor={(_, i) => String(i)}
        renderItem={() => null}
        common={common({ nextPageFailed: true, onRetryNextPage })}
      />,
    );
    fireEvent.press(screen.getByTestId('discover-load-more-error'));
    expect(onRetryNextPage).toHaveBeenCalledTimes(1);
  });

  it('shows no retry footer when the next page did not fail', () => {
    render(
      <ResultsList
        data={[]}
        keyExtractor={(_, i) => String(i)}
        renderItem={() => null}
        common={common({})}
      />,
    );
    expect(screen.queryByTestId('discover-load-more-error')).toBeNull();
  });
});

const WIDE_WIDTH = 1440;
const FIRST_ITEM = 1;
const SECOND_ITEM = 2;
const THIRD_ITEM = 3;

interface CounterProps {
  item: number;
}

function Counter({ item }: CounterProps) {
  const [taps, setTaps] = useState(0);
  return (
    <Text testID={`item-${item}`} onPress={() => setTaps(taps + 1)}>
      {taps}
    </Text>
  );
}

function pairedTree() {
  return (
    <ResultsList
      data={[FIRST_ITEM, SECOND_ITEM]}
      keyExtractor={(item) => String(item)}
      renderItem={({ item }) => <Counter item={item} />}
      headerExtra={<Text testID="header-extra">H</Text>}
      pairFirstItemWithHeader
      common={common({})}
    />
  );
}

describe('pairing the header with the first item on a wide screen', () => {
  beforeEach(() => {
    setPlatformOS('web');
  });

  afterEach(() => {
    setPlatformOS(NATIVE_OS);
    setWindowWidth(COMPACT_WIDTH);
  });

  it('renders the header beside the first item once, at 1440px', () => {
    setWindowWidth(WIDE_WIDTH);
    render(
      <ResultsList
        data={[FIRST_ITEM, SECOND_ITEM, THIRD_ITEM]}
        keyExtractor={(item) => String(item)}
        renderItem={({ item }) => <Text testID={`item-${item}`}>{item}</Text>}
        headerExtra={<Text testID="header-extra">H</Text>}
        pairFirstItemWithHeader
        common={common({})}
      />,
    );

    expect(screen.getByTestId('discover-top-pair')).toBeTruthy();
    expect(screen.getByTestId('item-1').props.children).toBe(1);
    expect(screen.getAllByTestId('item-1')).toHaveLength(1);
    expect(screen.getByTestId('item-2')).toBeTruthy();
  });

  it('keeps the paired item mounted and its state when the parent rerenders with a new renderItem', () => {
    setWindowWidth(WIDE_WIDTH);
    const view = render(pairedTree());
    fireEvent.press(screen.getByTestId('item-1'));
    view.rerender(pairedTree());

    expect(screen.getByTestId('item-1').props.children).toBe(1);
  });

  it('renders the header above the full list unchanged on a compact screen', () => {
    setWindowWidth(COMPACT_WIDTH);
    render(
      <ResultsList
        data={[FIRST_ITEM, SECOND_ITEM, THIRD_ITEM]}
        keyExtractor={(item) => String(item)}
        renderItem={({ item }) => <Text testID={`item-${item}`}>{item}</Text>}
        headerExtra={<Text testID="header-extra">H</Text>}
        pairFirstItemWithHeader
        common={common({})}
      />,
    );

    expect(screen.queryByTestId('discover-top-pair')).toBeNull();
    expect(screen.getByTestId('header-extra')).toBeTruthy();
    expect(screen.getByTestId('item-1')).toBeTruthy();
  });

  it('does not pair when the list has no items even at 1440px', () => {
    setWindowWidth(WIDE_WIDTH);
    render(
      <ResultsList
        data={[]}
        keyExtractor={(item) => String(item)}
        renderItem={() => null}
        headerExtra={<Text testID="header-extra">H</Text>}
        pairFirstItemWithHeader
        common={common({})}
      />,
    );

    expect(screen.queryByTestId('discover-top-pair')).toBeNull();
    expect(screen.getByTestId('header-extra')).toBeTruthy();
  });

  it('does not pair at 1440px when pairing was not requested', () => {
    setWindowWidth(WIDE_WIDTH);
    render(
      <ResultsList
        data={[FIRST_ITEM, SECOND_ITEM]}
        keyExtractor={(item) => String(item)}
        renderItem={({ item }) => <Text testID={`item-${item}`}>{item}</Text>}
        headerExtra={<Text testID="header-extra">H</Text>}
        common={common({})}
      />,
    );

    expect(screen.queryByTestId('discover-top-pair')).toBeNull();
    expect(screen.getByTestId('header-extra')).toBeTruthy();
    expect(screen.getByTestId('item-1')).toBeTruthy();
  });
});
