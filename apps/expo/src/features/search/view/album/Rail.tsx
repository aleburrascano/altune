import { useState, type ReactElement } from 'react';
import { FlatList, StyleSheet, View } from 'react-native';
import type { LayoutChangeEvent } from 'react-native';

import { ChevronRight } from 'lucide-react-native';

import {
  useWideWebLayout,
  HorizontalRail,
  Artwork,
  Tappable,
  Text,
  usePressableInteraction,
  type PressableInteractionState,
  radius,
  spacing,
  useTheme,
  borderWidth,
} from '@shared/ui';
import type { AlbumCardModel } from '@features/search/core/detailRows';
import { SECTION_CAP } from '@features/search/view/useDiscographyFilter';
import {
  DETAIL_GUTTER,
  DISCOGRAPHY_CARD_SIZE,
  gridCellWidthFor,
  gridColumnsFor,
  sharedStyles,
} from '@features/search/view/detailStyles';

function railKey(album: AlbumCardModel): string {
  return album.key;
}

interface SeeAllProps {
  typeKey: string;
  typeLabel: string;
  total: number;
  onPress: () => void;
  size: number;
}

interface PressState {
  pressed: boolean;
}

interface ThemeProps {
  theme: ReturnType<typeof useTheme>;
}

interface RailListItem {
  item: AlbumCardModel;
  index: number;
}

interface GridGeometry {
  columns: number;
  cardWidth: number;
}

function seeAllStyle(theme: ReturnType<typeof useTheme>, size: number) {
  return ({ pressed }: PressState) => [
    styles.seeAll,
    { width: size, height: size },
    { backgroundColor: theme.color.surface2 },
    pressed ? sharedStyles.pressed : null,
  ];
}

function seeAllPressableProps(props: SeeAllProps, theme: ReturnType<typeof useTheme>) {
  return {
    action: 'search.detail.discography.see_all',
    testID: `detail-see-all-${props.typeKey}`,
    onPress: props.onPress,
    accessibilityRole: 'button' as const,
    accessibilityLabel: `See all ${props.total} ${props.typeLabel.toLowerCase()}`,
    style: seeAllStyle(theme, props.size),
  };
}

function SeeAllContent({ theme }: ThemeProps): ReactElement {
  return (
    <>
      <ChevronRight size={20} color={theme.color.accent} />
      <Text variant="label" tone="accent" style={styles.seeAllText}>
        See all
      </Text>
    </>
  );
}

function SeeAllButton(props: SeeAllProps): ReactElement {
  const theme = useTheme();
  return (
    <Tappable {...seeAllPressableProps(props, theme)}>
      <SeeAllContent theme={theme} />
    </Tappable>
  );
}

interface AlbumRailProps {
  items: readonly AlbumCardModel[];
  total: number;
  hasMore: boolean;
  typeKey: string;
  typeLabel: string;
  onSeeAll: () => void;
}

function seeAllPropsFor(props: AlbumRailProps, size: number): SeeAllProps {
  return {
    typeKey: props.typeKey,
    typeLabel: props.typeLabel,
    total: props.total,
    onPress: props.onSeeAll,
    size,
  };
}

function railFooter(
  props: AlbumRailProps,
  size: number = DISCOGRAPHY_CARD_SIZE,
): ReactElement | null {
  return props.hasMore ? <SeeAllButton {...seeAllPropsFor(props, size)} /> : null;
}

interface RailCardProps {
  item: AlbumCardModel;
  index: number;
  typeKey: string;
  typeLabel: string;
}

function RailCard(props: RailCardProps): ReactElement {
  return (
    <AlbumCard
      album={props.item}
      testID={`detail-${props.typeKey}-${props.index}`}
      typeLabel={props.typeLabel}
      onPress={props.item.onPress}
    />
  );
}

function railStyleProps() {
  return { style: styles.rail, contentContainerStyle: styles.railContent };
}

function railStaticProps() {
  return {
    testID: 'detail-discography-rail',
    initialNumToRender: SECTION_CAP,
    keyExtractor: railKey,
    ...railStyleProps(),
  };
}

function railDynamicProps(props: AlbumRailProps) {
  return {
    renderItem: ({ item, index }: RailListItem) => (
      <RailCard item={item} index={index} typeKey={props.typeKey} typeLabel={props.typeLabel} />
    ),
    ListFooterComponent: railFooter(props),
  };
}

function AlbumRailList(props: AlbumRailProps): ReactElement {
  return <HorizontalRail {...railStaticProps()} {...railDynamicProps(props)} data={props.items} />;
}

type GridCardProps = RailCardProps & { cardWidth: number };

function gridCardProps(props: GridCardProps) {
  return {
    album: props.item,
    testID: `detail-${props.typeKey}-${props.index}`,
    typeLabel: props.typeLabel,
    onPress: props.item.onPress,
    cardWidth: props.cardWidth,
    isGrid: true,
  };
}

function GridCard(props: GridCardProps): ReactElement {
  return <AlbumCard {...gridCardProps(props)} />;
}

function gridStaticProps(columns: number) {
  return {
    testID: 'detail-discography-grid',
    numColumns: columns,
    initialNumToRender: SECTION_CAP,
    keyExtractor: railKey,
    columnWrapperStyle: styles.gridRow,
    contentContainerStyle: styles.gridContent,
  };
}

function gridDynamicProps(props: AlbumRailProps, cardWidth: number) {
  return {
    renderItem: ({ item, index }: RailListItem) => (
      <GridCard
        item={item}
        index={index}
        typeKey={props.typeKey}
        typeLabel={props.typeLabel}
        cardWidth={cardWidth}
      />
    ),
    ListFooterComponent: railFooter(props, cardWidth),
  };
}

function onGridLayout(setWidth: (width: number) => void) {
  return (event: LayoutChangeEvent) => setWidth(event.nativeEvent.layout.width);
}

function gridGeometry(width: number): GridGeometry {
  const columns = gridColumnsFor(width);
  const cardWidth = width > 0 ? gridCellWidthFor(width, columns) : DISCOGRAPHY_CARD_SIZE;
  return { columns, cardWidth };
}

function AlbumGrid(props: AlbumRailProps): ReactElement {
  const [width, setWidth] = useState(0);
  const { columns, cardWidth } = gridGeometry(width);
  return (
    <View testID="detail-discography-grid-measure" onLayout={onGridLayout(setWidth)}>
      <FlatList
        key={`detail-discography-grid-${columns}`}
        {...gridStaticProps(columns)}
        {...gridDynamicProps(props, cardWidth)}
        data={props.items}
      />
    </View>
  );
}

export function AlbumRail(props: AlbumRailProps): ReactElement {
  const wide = useWideWebLayout();
  if (wide) {
    return <AlbumGrid {...props} />;
  }
  return <AlbumRailList {...props} />;
}

interface YearCaptionProps {
  year: string | null;
}

interface TrackCountCaptionProps {
  trackCount: number | null;
}

interface CardTitleProps {
  title: string;
}

function YearCaption({ year }: YearCaptionProps): ReactElement | null {
  if (year === null) return null;
  return (
    <Text variant="caption" tone="tertiary">
      {year}
    </Text>
  );
}

function TrackCountCaption({ trackCount }: TrackCountCaptionProps): ReactElement | null {
  if (trackCount === null) return null;
  return (
    <Text variant="caption" tone="tertiary">
      {trackCount} tracks
    </Text>
  );
}

interface CardMetaProps {
  year: string | null;
  trackCount: number | null;
}

function CardMeta({ year, trackCount }: CardMetaProps): ReactElement {
  return (
    <>
      <YearCaption year={year} />
      <TrackCountCaption trackCount={trackCount} />
    </>
  );
}

interface AlbumCardProps {
  album: AlbumCardModel;
  testID: string;
  typeLabel: string;
  onPress: () => void;
  cardWidth?: number;
  isGrid?: boolean;
}

function albumCardLabel(
  props: AlbumCardProps,
  year: string | null,
  trackCount: number | null,
): string {
  const yearPart = year !== null && year !== '' ? `, ${year}` : '';
  const trackPart = trackCount !== null ? `, ${trackCount} tracks` : '';
  return `${props.typeLabel}: ${props.album.title}${yearPart}${trackPart}`;
}

type CardTheme = ReturnType<typeof useTheme>;

function gridCardStyles(theme: CardTheme, { hovered, focused }: PressableInteractionState) {
  return [
    styles.gridCard,
    hovered ? { backgroundColor: theme.color.surface2 } : null,
    { borderColor: focused ? theme.color.accent : 'transparent' },
  ];
}

function railCardStyle(cardWidth: number) {
  return (interaction: PressableInteractionState) => [
    styles.card,
    { width: cardWidth },
    interaction.pressed ? sharedStyles.pressed : null,
  ];
}

function gridCardStyle(theme: ReturnType<typeof useTheme>, cardWidth: number) {
  return (interaction: PressableInteractionState) => [
    styles.card,
    { width: cardWidth },
    ...gridCardStyles(theme, interaction),
    interaction.pressed ? sharedStyles.pressed : null,
  ];
}

interface AlbumCardPressableArgs {
  props: AlbumCardProps;
  year: string | null;
  trackCount: number | null;
}

function albumCardPressableProps({ props, year, trackCount }: AlbumCardPressableArgs) {
  return {
    action: 'search.detail.discography.album',
    testID: props.testID,
    onPress: props.onPress,
    accessibilityRole: 'button' as const,
    accessibilityLabel: albumCardLabel(props, year, trackCount),
  };
}

function CardTitle({ title }: CardTitleProps): ReactElement {
  return (
    <Text variant="label" numberOfLines={2} style={styles.cardTitle}>
      {title}
    </Text>
  );
}

interface CardBodyProps {
  album: AlbumCardModel;
  year: string | null;
  trackCount: number | null;
  cardWidth: number;
}

interface CardArtworkProps {
  album: AlbumCardModel;
  cardWidth: number;
}

function CardArtwork(props: CardArtworkProps): ReactElement {
  return (
    <Artwork
      uri={props.album.imageUrl}
      size={props.cardWidth}
      radius={radius.md}
      accessibilityLabel={props.album.title}
    />
  );
}

function CardBody(props: CardBodyProps): ReactElement {
  return (
    <>
      <CardArtwork album={props.album} cardWidth={props.cardWidth} />
      <CardTitle title={props.album.title} />
      <CardMeta year={props.year} trackCount={props.trackCount} />
    </>
  );
}

function AlbumCard(props: AlbumCardProps): ReactElement {
  const theme = useTheme();
  const { year, trackCount } = props.album;
  const cardWidth = props.cardWidth ?? DISCOGRAPHY_CARD_SIZE;
  const { pressableProps } = usePressableInteraction(
    props.isGrid === true ? gridCardStyle(theme, cardWidth) : railCardStyle(cardWidth),
  );
  return (
    <Tappable {...albumCardPressableProps({ props, year, trackCount })} {...pressableProps}>
      <CardBody album={props.album} year={year} trackCount={trackCount} cardWidth={cardWidth} />
    </Tappable>
  );
}

const styles = StyleSheet.create({
  rail: { marginHorizontal: -DETAIL_GUTTER },
  railContent: { paddingHorizontal: DETAIL_GUTTER, gap: spacing.md },
  card: {
    width: DISCOGRAPHY_CARD_SIZE,
  },
  gridCard: {
    borderWidth: borderWidth.emphasis,
    borderRadius: radius.md,
  },
  cardTitle: { marginTop: spacing.xs },
  seeAll: {
    width: DISCOGRAPHY_CARD_SIZE,
    height: DISCOGRAPHY_CARD_SIZE,
    alignItems: 'center',
    justifyContent: 'center',
    borderRadius: radius.md,
    gap: spacing.xs,
  },
  seeAllText: { textAlign: 'center' },
  gridRow: { gap: spacing.md, marginBottom: spacing.md },
  gridContent: { gap: spacing.md },
});
