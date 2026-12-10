import { useState, type ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';

import { Tappable, Text, HorizontalRail, spacing } from '@shared/ui';
import type { DetailRoute } from '@features/search/core/detailNavigation';
import type { UnreleasedWhere } from '@features/search/core/viewFilter';
import {
  useArtistUnreleased,
  type ArtistUnreleasedState,
} from '@features/search/view/artist/useUnreleased';
import type { UnreleasedRowModel } from '@features/search/view/unreleasedRows';
import { useUnreleasedCard } from '@features/search/view/unreleased/useTracks';
import { FilterChips, type ChipGroup } from '@features/search/view/DiscographySections';
import { DETAIL_GUTTER } from '@features/search/view/detailStyles';
import { AlbumCardsSkeleton } from '@features/search/view/detail/Skeleton';
import { Section, SectionError } from '@features/search/view/Section';
import { UnreleasedCard } from '@features/search/view/unreleased/Card';
import { UnreleasedVersionsSheet } from '@features/search/view/unreleased/VersionsSheet';

interface UnreleasedRowProps {
  row: UnreleasedRowModel;
}
interface UnreleasedListProps {
  rows: readonly UnreleasedRowModel[];
}
interface ArtistUnreleasedProps {
  detailRoute: DetailRoute;
}
type RailSectionProps = UnreleasedListProps & Pick<ArtistUnreleasedState, 'openAll'>;
interface RetryProps {
  onRetry: () => void;
}

function useVersionsSheet(row: UnreleasedRowModel) {
  const [open, setOpen] = useState(false);
  function onOpen() {
    setOpen(true);
  }
  if (!row.hasManyVersions) return { onOpen, onLongPress: undefined, sheet: null };
  const props = { row, visible: open, onClose: () => setOpen(false) };
  return { onOpen, onLongPress: onOpen, sheet: <UnreleasedVersionsSheet {...props} /> };
}

export function UnreleasedRow({ row }: UnreleasedRowProps): ReactElement {
  const card = useUnreleasedCard(row.cardTarget);
  const versions = useVersionsSheet(row);
  return (
    <>
      <UnreleasedCard row={row} card={card} versions={versions} />
      {versions.sheet}
    </>
  );
}

function unreleasedKey(row: UnreleasedRowModel): string {
  return row.key;
}

interface UnreleasedItemInfo {
  item: UnreleasedRowModel;
}

function renderUnreleasedRow({ item }: UnreleasedItemInfo): ReactElement {
  return <UnreleasedRow row={item} />;
}

const RAIL_LAYOUT = { testID: 'detail-unreleased-rail', keyExtractor: unreleasedKey };

function UnreleasedRail({ rows }: UnreleasedListProps): ReactElement {
  return (
    <HorizontalRail
      {...RAIL_LAYOUT}
      {...railStyle()}
      data={rows}
      renderItem={renderUnreleasedRow}
    />
  );
}

function railStyle() {
  return { style: styles.rail, contentContainerStyle: styles.railContent };
}

const SECTION_LABEL = 'Not on streaming';
const RELEASED: UnreleasedWhere = 'released';
const UNRELEASED: UnreleasedWhere = 'unreleased';

function trackGroups(rows: readonly UnreleasedRowModel[]): ChipGroup[] {
  const released = rows.filter((row) => row.isReleased).length;
  const groups = [
    { type: RELEASED, label: 'Released', count: released },
    { type: UNRELEASED, label: 'Unreleased', count: rows.length - released },
  ];
  return groups.filter((g) => g.count > 0);
}

function inGroup(rows: readonly UnreleasedRowModel[], type: string): UnreleasedRowModel[] {
  return rows.filter((row) => row.isReleased === (type === RELEASED));
}

function useTrackFilter(rows: readonly UnreleasedRowModel[]) {
  const groups = trackGroups(rows);
  const [picked, setPicked] = useState<string | null>(null);
  const activeType = groups.some((g) => g.type === picked) ? picked : groups[0]?.type;
  return { groups, activeType: activeType ?? UNRELEASED, onSelect: setPicked };
}

const CHIP_IDS = {
  action: 'search.detail.unreleased.select',
  testIDPrefix: 'detail-unreleased-group',
};

const RAIL_CAP = 20;
const SEE_ALL_HIT_SLOP = 8;

interface SeeAllProps {
  total: number;
  onPress: () => void;
}
type SeeAllWhereProps = RailSectionProps & { where: UnreleasedWhere; total: number };

const SEE_ALL_STATIC = {
  action: 'search.detail.artist.unreleased.see_all',
  testID: 'detail-unreleased-see-all',
  hitSlop: SEE_ALL_HIT_SLOP,
  accessibilityRole: 'button' as const,
};

function seeAllPressable({ total, onPress }: SeeAllProps) {
  return { ...SEE_ALL_STATIC, onPress, accessibilityLabel: `See all (${total})` };
}

function SeeAllButton(props: SeeAllProps): ReactElement {
  return (
    <Tappable {...seeAllPressable(props)} style={styles.seeAll}>
      <Text variant="caption" tone="accent">{`See all (${props.total})`}</Text>
    </Tappable>
  );
}

function SeeAll(props: SeeAllWhereProps): ReactElement | null {
  if (props.total <= RAIL_CAP) return null;
  return <SeeAllButton total={props.total} onPress={() => props.openAll(props.where)} />;
}

function useRailView(rows: readonly UnreleasedRowModel[]) {
  const filter = useTrackFilter(rows);
  const where = filter.activeType === RELEASED ? RELEASED : UNRELEASED;
  return { filter, where, shown: inGroup(rows, filter.activeType) };
}

function RailBody(props: RailSectionProps): ReactElement {
  const { filter, where, shown } = useRailView(props.rows);
  return (
    <>
      <FilterChips {...filter} {...CHIP_IDS} />
      <SeeAll {...props} where={where} total={shown.length} />
      <UnreleasedRail rows={shown.slice(0, RAIL_CAP)} />
    </>
  );
}

function UnreleasedSection(props: RailSectionProps): ReactElement {
  return (
    <View testID="detail-unreleased">
      <Section label={SECTION_LABEL}>
        <RailBody {...props} />
      </Section>
    </View>
  );
}

function UnreleasedLoading(): ReactElement {
  return (
    <View testID="detail-unreleased-loading">
      <Section label={SECTION_LABEL}>
        <AlbumCardsSkeleton />
      </Section>
    </View>
  );
}

const FAILED_MESSAGE = "Couldn't load unreleased tracks";

function UnreleasedFailed({ onRetry }: RetryProps): ReactElement {
  const error = { testIDPrefix: 'detail-unreleased', message: FAILED_MESSAGE, onRetry };
  return (
    <Section label={SECTION_LABEL}>
      <SectionError {...error} />
    </Section>
  );
}

export function ArtistUnreleased({ detailRoute }: ArtistUnreleasedProps): ReactElement | null {
  const { rows, isLoading, isFailed, retry, openAll } = useArtistUnreleased(detailRoute);
  if (rows.length > 0) return <UnreleasedSection rows={rows} openAll={openAll} />;
  if (isLoading) return <UnreleasedLoading />;
  return isFailed ? <UnreleasedFailed onRetry={retry} /> : null;
}

const styles = StyleSheet.create({
  rail: { marginHorizontal: -DETAIL_GUTTER },
  seeAll: { alignSelf: 'flex-end', marginBottom: spacing.sm },
  railContent: { paddingHorizontal: DETAIL_GUTTER, gap: spacing.md },
});
