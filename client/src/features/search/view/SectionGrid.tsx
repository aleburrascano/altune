import { useState, type ReactElement } from 'react';
import {
  StyleSheet,
  View,
  type LayoutChangeEvent,
  type StyleProp,
  type ViewStyle,
} from 'react-native';

import {
  Card,
  Text,
  radius,
  spacing,
  useTheme,
  Artwork,
  Tappable,
  usePressableInteraction,
  borderWidth,
} from '@shared/ui';
import { kindLabel, resultKey } from '@features/search/core/resultDisplay';
import type { DiscoveryResult } from '@shared/catalog';
import type { ResultTapHandler } from '@features/search/view/useResultTap';

const WIDE_GRID_MIN_WIDTH = 1080;
const MEDIUM_GRID_MIN_WIDTH = 920;
const WIDE_GRID_COLUMNS = 6;
const MEDIUM_GRID_COLUMNS = 5;
const NARROW_GRID_COLUMNS = 4;

function gridColumnsFor(contentWidth: number): number {
  if (contentWidth >= WIDE_GRID_MIN_WIDTH) return WIDE_GRID_COLUMNS;
  if (contentWidth >= MEDIUM_GRID_MIN_WIDTH) return MEDIUM_GRID_COLUMNS;
  return NARROW_GRID_COLUMNS;
}

const DEFAULT_GRID_WIDTH = 760;

export function useGridColumns(): [number, (event: LayoutChangeEvent) => void] {
  const [gridWidth, setGridWidth] = useState(DEFAULT_GRID_WIDTH);
  return [
    gridColumnsFor(gridWidth),
    (event: LayoutChangeEvent) => setGridWidth(event.nativeEvent.layout.width),
  ];
}

interface GridCardArtProps {
  item: DiscoveryResult;
}

function GridCardArt({ item }: GridCardArtProps): ReactElement {
  const artRadius = item.kind === 'artist' ? radius.full : radius.md;
  return (
    <Artwork uri={item.image_url} size={96} radius={artRadius} accessibilityLabel={item.title} />
  );
}

interface GridCardBodyProps {
  item: DiscoveryResult;
  cardStyle: StyleProp<ViewStyle>;
  testID: string;
}

function GridCardBody({ item, cardStyle, testID }: GridCardBodyProps): ReactElement {
  return (
    <Card testID={testID} style={cardStyle}>
      <GridCardArt item={item} />
      <Text variant="bodyStrong" numberOfLines={1} style={styles.gridTitle}>
        {item.title}
      </Text>
    </Card>
  );
}

interface GridContext {
  columns: number;
  onPress: ResultTapHandler;
}

function restingGridCardStyle() {
  return [styles.gridCard];
}

function highlightedGridCardStyle(theme: ReturnType<typeof useTheme>) {
  return [styles.gridCard, { borderColor: theme.color.accent }];
}

function gridCardPressableProps(item: DiscoveryResult, position: number, grid: GridContext) {
  return {
    testID: `discover-grid-card-${item.kind}-${position}`,
    onPress: () => grid.onPress(item, position),
    accessibilityRole: 'button' as const,
    accessibilityLabel: `${item.title}, ${kindLabel(item.kind)}`,
  };
}

const FULL_WIDTH_PERCENT = 100;

function percentBasis(columns: number): `${number}%` {
  return `${FULL_WIDTH_PERCENT / columns}%`;
}

function gridCardSlotStyle(columns: number) {
  const slot = [{ flexBasis: percentBasis(columns) }, styles.gridCardSlot];
  return () => slot;
}

interface GridResultCardProps {
  item: DiscoveryResult;
  position: number;
  grid: GridContext;
}

function GridResultCard({ item, position, grid }: GridResultCardProps): ReactElement {
  const theme = useTheme();
  const { hovered, focused, pressableProps } = usePressableInteraction(
    gridCardSlotStyle(grid.columns),
  );
  const testID = `discover-grid-card-body-${item.kind}-${position}`;
  return (
    <Tappable
      action="discover.grid.open"
      {...gridCardPressableProps(item, position, grid)}
      {...pressableProps}
    >
      <GridCardBody
        item={item}
        cardStyle={hovered || focused ? highlightedGridCardStyle(theme) : restingGridCardStyle()}
        testID={testID}
      />
    </Tappable>
  );
}

type SectionGridProps = { items: readonly DiscoveryResult[] } & GridContext;

function GridResultCards({ items, columns, onPress }: SectionGridProps): ReactElement[] {
  const grid = { columns, onPress };
  return items.map((item, position) => (
    <GridResultCard key={resultKey(item, position)} item={item} position={position} grid={grid} />
  ));
}

export function SectionGrid({ items, columns, onPress }: SectionGridProps): ReactElement {
  return (
    <View style={styles.grid} testID={`discover-grid-${items[0]?.kind ?? ''}`}>
      <GridResultCards items={items} columns={columns} onPress={onPress} />
    </View>
  );
}

const styles = StyleSheet.create({
  grid: { flexDirection: 'row', flexWrap: 'wrap' },
  gridCardSlot: { padding: spacing.xs },
  gridCard: { alignItems: 'center', borderWidth: borderWidth.emphasis, borderColor: 'transparent' },
  gridTitle: { marginTop: spacing.sm, textAlign: 'center' },
});
