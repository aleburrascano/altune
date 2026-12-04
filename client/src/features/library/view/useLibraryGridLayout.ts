import { useState } from 'react';
import { useWindowDimensions, type LayoutChangeEvent } from 'react-native';

import {
  CONTENT_MAX_WIDTH,
  SCREEN_HORIZONTAL_PADDING,
  spacing,
  useWideWebLayout,
} from '@shared/ui';

import {
  avatarColumns,
  cellSize,
  coverColumns,
  wideCoverColumns,
} from '@features/library/core/gridColumns';

export const GRID_GAP = spacing.md;

type LibraryGridKind = 'cover' | 'avatar';
interface LibraryGridLayout {
  columns: number;
  cellSize: number;
  onLayout: (event: LayoutChangeEvent) => void;
}

function clampedAtZero(value: number): number {
  return Math.max(0, value);
}

function useMeasuredWidth() {
  const [measuredWidth, setMeasuredWidth] = useState<number | null>(null);
  function onLayout(event: LayoutChangeEvent) {
    const measured = event.nativeEvent.layout.width;
    if (measured === 0) return;
    setMeasuredWidth(measured);
  }
  return { measuredWidth, onLayout };
}

function narrowGridSpan(windowWidth: number) {
  return { width: windowWidth, horizontalPadding: SCREEN_HORIZONTAL_PADDING };
}

function wideGridSpan(windowWidth: number, measuredWidth: number | null) {
  if (measuredWidth == null) {
    return {
      width: Math.min(windowWidth, CONTENT_MAX_WIDTH),
      horizontalPadding: SCREEN_HORIZONTAL_PADDING,
    };
  }
  return { width: measuredWidth, horizontalPadding: 0 };
}

function gridColumns(
  kind: LibraryGridKind,
  coverColumnsFor: (width: number) => number,
  width: number,
): number {
  return kind === 'cover' ? coverColumnsFor(width) : avatarColumns(width);
}

export function useLibraryGridLayout(kind: LibraryGridKind): LibraryGridLayout {
  const { width: windowWidth } = useWindowDimensions();
  const { measuredWidth, onLayout } = useMeasuredWidth();
  const isWideWeb = useWideWebLayout();
  const { width, horizontalPadding } = isWideWeb
    ? wideGridSpan(windowWidth, measuredWidth)
    : narrowGridSpan(windowWidth);
  const columns = gridColumns(kind, isWideWeb ? wideCoverColumns : coverColumns, width);
  const measuredCell = cellSize({ width, columns, gap: GRID_GAP, horizontalPadding });

  return { columns, cellSize: clampedAtZero(measuredCell), onLayout };
}
