import { useState, type ReactElement } from 'react';
import {
  FlatList,
  StyleSheet,
  View,
  useWindowDimensions,
  type LayoutChangeEvent,
} from 'react-native';

import { SearchBar, SortControl, type SortOption, Text, spacing, useTheme } from '@shared/ui';
import { useDebouncedValue } from '@shared/concurrency';
import { useTelemetry, type Telemetry } from '@shared/telemetry';
import type { DiscoveryResult, UnreleasedTrack } from '@shared/catalog';
import type { DetailHandoff, Navigator } from '@shared/navigation';

import {
  unreleasedView,
  type UnreleasedSort,
  type UnreleasedWhat,
  type UnreleasedWhere,
} from '@features/search/core/unreleasedView';
import { MAX_QUERY_LENGTH } from '@features/search/core/searchPaging';
import { DetailHandoffProvider } from '@features/search/view/useDetailHandoff';
import { DetailNavigatorProvider } from '@features/search/view/DetailNavigatorProvider';
import {
  useUnreleasedTracks,
  type UnreleasedTracksState,
} from '@features/search/view/useUnreleasedTracks';
import {
  DETAIL_GUTTER,
  RELATED_CARD_WIDTH,
  cardColumnsFor,
} from '@features/search/view/detailStyles';
import { FilterChips, type ChipGroup } from '@features/search/view/DiscographySections';
import { AlbumCardsSkeleton } from '@features/search/view/DetailSkeleton';
import { SectionError } from '@features/search/view/Section';
import { UnreleasedRow } from '@features/search/view/ArtistUnreleased';

interface ArtistProps {
  artist: DiscoveryResult;
}
type ListProps = ArtistProps & { tracks: readonly UnreleasedTrack[] };
interface RowInfo {
  item: UnreleasedTrack;
}
interface RetryProps {
  onRetry: () => void;
}
interface ControlsProps {
  tracks: readonly UnreleasedTrack[];
  shownCount: number;
  choice: ViewChoice;
}
interface BodyProps {
  artist: DiscoveryResult;
  state: UnreleasedTracksState;
  choice: ViewChoice;
  shown: readonly UnreleasedTrack[];
  query: string;
}
interface ScreenProps {
  handoff: DetailHandoff;
  navigator: Navigator;
  where?: string | undefined;
}
type BodyOwnProps = ArtistProps & { where?: string | undefined };

const INITIAL_ROWS_RENDERED = 12;
const PENDING_NOTE = 'Still finding more';
const EMPTY_NOTE = 'No playable tracks for this artist';
const SEARCH_DEBOUNCE_MS = 250;
const SEARCH_PLACEHOLDER = 'Search these tracks';
const NO_MATCHES_NOTE = 'No matches';
const FAILED_MESSAGE = "Couldn't load unreleased tracks";
const CHIP_IDS = { action: 'search.detail.unreleased.filter', isActionPerChip: true };
const SORT_IDS = { action: 'search.detail.unreleased.sort.open', testID: 'detail-unreleased-sort' };
const SORT_OPTIONS: SortOption<UnreleasedSort>[] = [
  { key: 'popular', label: 'Popular' },
  { key: 'best_quality', label: 'Best quality' },
  { key: 'most_versions', label: 'Most versions' },
  { key: 'newest', label: 'Newest' },
];
const SCREEN_TITLE = 'Not on streaming';
const WHERES: readonly UnreleasedWhere[] = ['all', 'released', 'unreleased'];

function trackKey(track: UnreleasedTrack): string {
  return track.key;
}

function isWhere(value: string | undefined): value is UnreleasedWhere {
  return WHERES.some((where) => where === value);
}

function railFirstChipWhere(tracks: readonly UnreleasedTrack[]): UnreleasedWhere {
  return tracks.some((t) => t.off_streaming) ? 'released' : 'unreleased';
}

function rowRenderer(artist: DiscoveryResult) {
  return function renderRow({ item }: RowInfo): ReactElement {
    return (
      <View style={styles.row}>
        <UnreleasedRow artist={artist} track={item} />
      </View>
    );
  };
}

interface ListState {
  isPending: boolean;
}
interface QueryProps {
  query: string;
}
type ListFrameProps = ListProps & ListState & QueryProps;

interface NoteProps {
  testID: string;
  text: string;
}

function Note({ testID, text }: NoteProps): ReactElement {
  return (
    <Text variant="body" tone="secondary" style={styles.note} testID={testID}>
      {text}
    </Text>
  );
}

function StillFinding(): ReactElement {
  return <Note testID="detail-unreleased-all-pending" text={PENDING_NOTE} />;
}

function EmptyNote({ query }: QueryProps): ReactElement {
  if (query !== '') {
    const text = `${NO_MATCHES_NOTE} for “${query}”`;
    return <Note testID="detail-unreleased-all-no-matches" text={text} />;
  }
  return <Note testID="detail-unreleased-all-empty" text={EMPTY_NOTE} />;
}

function listExtras({ isPending, query }: ListFrameProps) {
  return {
    ListEmptyComponent: isPending ? null : <EmptyNote query={query} />,
    ListFooterComponent: isPending ? <StillFinding /> : null,
    contentContainerStyle: styles.content,
  };
}

function listProps(props: ListFrameProps) {
  return {
    testID: 'detail-unreleased-all-list',
    data: props.tracks,
    keyExtractor: trackKey,
    renderItem: rowRenderer(props.artist),
    initialNumToRender: INITIAL_ROWS_RENDERED,
    ...listExtras(props),
  };
}

const SIDE_GUTTERS = DETAIL_GUTTER + DETAIL_GUTTER;

function gridProps(columns: number) {
  return { numColumns: columns, columnWrapperStyle: columns > 1 ? styles.gridRow : undefined };
}

function UnreleasedList(props: ListFrameProps): ReactElement {
  const [width, setWidth] = useState(useWindowDimensions().width);
  const columns = cardColumnsFor(Math.max(0, width - SIDE_GUTTERS), RELATED_CARD_WIDTH);
  function onLayout(event: LayoutChangeEvent): void {
    setWidth(event.nativeEvent.layout.width);
  }
  return (
    <View testID="detail-unreleased-all-measure" style={styles.screen} onLayout={onLayout}>
      <FlatList key={`unreleased-all-${columns}`} {...gridProps(columns)} {...listProps(props)} />
    </View>
  );
}

function isWhat(value: string): value is UnreleasedWhat {
  return value === 'all' || value === 'playable';
}

function initialWhereFor(
  tracks: readonly UnreleasedTrack[],
  where: string | undefined,
): UnreleasedWhere {
  return isWhere(where) ? where : railFirstChipWhere(tracks);
}

function useViewChoice(tracks: readonly UnreleasedTrack[], where: string | undefined) {
  const initialWhere = initialWhereFor(tracks, where);
  const [sort, setSort] = useState<UnreleasedSort>('popular');
  const [pickedWhere, setWhere] = useState<UnreleasedWhere | null>(null);
  const [what, setWhat] = useState<UnreleasedWhat>('all');
  return { sort, setSort, where: pickedWhere ?? initialWhere, setWhere, what, setWhat };
}

type ViewChoice = ReturnType<typeof useViewChoice>;

function whereGroups(tracks: readonly UnreleasedTrack[]): ChipGroup[] {
  const released = unreleasedView(tracks, 'popular', 'released', 'all').length;
  return [
    { type: 'released', label: 'Released', count: released },
    { type: 'unreleased', label: 'Unreleased', count: tracks.length - released },
  ];
}

function whatGroups(tracks: readonly UnreleasedTrack[], where: UnreleasedWhere): ChipGroup[] {
  const inWhere = unreleasedView(tracks, 'popular', where, 'all');
  const playable = unreleasedView(tracks, 'popular', where, 'playable');
  return [
    { type: 'all', label: 'All', count: inWhere.length },
    { type: 'playable', label: 'Playable', count: playable.length },
  ];
}

type RecordUserAction = Telemetry['recordUserAction'];

function recordSortPick(recordUserAction: RecordUserAction, key: UnreleasedSort): void {
  recordUserAction({ action: `search.detail.unreleased.sort.${key}`, outcome: 'tapped' });
}

function sortPicker(recordUserAction: RecordUserAction, choice: ViewChoice) {
  return (key: UnreleasedSort): void => {
    recordSortPick(recordUserAction, key);
    choice.setSort(key);
  };
}

function sortProps(recordUserAction: RecordUserAction, { shownCount, choice }: ControlsProps) {
  return {
    count: shownCount,
    noun: 'track',
    sortKey: choice.sort,
    options: SORT_OPTIONS,
    onSortChange: sortPicker(recordUserAction, choice),
    ...SORT_IDS,
  };
}

function ViewControls(props: ControlsProps): ReactElement {
  const { tracks, choice } = props;
  const { recordUserAction } = useTelemetry();
  return (
    <View style={styles.controls}>
      <SortControl {...sortProps(recordUserAction, props)} />
      <FilterChips {...whereChips(tracks, choice)} />
      <FilterChips {...whatChips(tracks, choice)} />
    </View>
  );
}

function whereChips(tracks: readonly UnreleasedTrack[], choice: ViewChoice) {
  return {
    ...CHIP_IDS,
    groups: whereGroups(tracks),
    activeType: choice.where,
    onSelect: (type: string) => isWhere(type) && choice.setWhere(type),
    testIDPrefix: 'detail-unreleased-all-where',
  };
}

function whatChips(tracks: readonly UnreleasedTrack[], choice: ViewChoice) {
  return {
    ...CHIP_IDS,
    groups: whatGroups(tracks, choice.where),
    activeType: choice.what,
    onSelect: (type: string) => isWhat(type) && choice.setWhat(type),
    testIDPrefix: 'detail-unreleased-all-what',
  };
}

function ScreenTitle(): ReactElement {
  return (
    <Text variant="title" style={styles.title}>
      {SCREEN_TITLE}
    </Text>
  );
}

function UnreleasedFailed({ onRetry }: RetryProps): ReactElement {
  const error = { testIDPrefix: 'detail-unreleased-all', message: FAILED_MESSAGE, onRetry };
  return <SectionError {...error} />;
}

function keepTyping(): void {}

interface SearchBoxProps {
  value: string;
  onChange: (text: string) => void;
}

function SearchBox({ value, onChange }: SearchBoxProps): ReactElement {
  const theme = useTheme();
  return (
    <View style={styles.search}>
      <SearchBar
        value={value}
        onChangeText={onChange}
        onSubmitEditing={keepTyping}
        onClear={() => {
          onChange('');
        }}
        placeholder={SEARCH_PLACEHOLDER}
        maxLength={MAX_QUERY_LENGTH}
        testID="detail-unreleased-all-search"
        theme={theme}
      />
    </View>
  );
}

function UnreleasedAllBody({ artist, where: initialWhere }: BodyOwnProps): ReactElement {
  const [typed, setTyped] = useState('');
  const query = useDebouncedValue(typed.trim(), SEARCH_DEBOUNCE_MS);
  const full = useUnreleasedTracks(artist);
  const state = useUnreleasedTracks(artist, query);
  const choice = useViewChoice(full.tracks, initialWhere);
  const shown = unreleasedView(state.tracks, choice.sort, choice.where, choice.what);
  const canvas = useTheme().color.canvas;
  return (
    <View style={[styles.screen, { backgroundColor: canvas }]} testID="detail-unreleased-all">
      <ScreenTitle />
      <SearchBox value={typed} onChange={setTyped} />
      <BodyStates {...{ artist, state, choice, shown, query }} />
    </View>
  );
}

function LoadedBody({ artist, state, choice, shown, query }: BodyProps): ReactElement {
  const controls = { tracks: state.tracks, shownCount: shown.length, choice };
  return (
    <>
      <ViewControls {...controls} />
      <UnreleasedList artist={artist} tracks={shown} isPending={state.isPending} query={query} />
    </>
  );
}

function BodyStates(props: BodyProps): ReactElement {
  const { state } = props;
  const isEmpty = state.tracks.length === 0;
  if (isEmpty && state.isLoading) return <AlbumCardsSkeleton />;
  if (isEmpty && state.isFailed) return <UnreleasedFailed onRetry={state.retry} />;
  return <LoadedBody {...props} />;
}

export function UnreleasedAllScreen({ handoff, navigator, where }: ScreenProps): ReactElement {
  return (
    <DetailNavigatorProvider navigator={navigator}>
      <DetailHandoffProvider value={handoff}>
        <UnreleasedAllBody artist={handoff.tapped} where={where} />
      </DetailHandoffProvider>
    </DetailNavigatorProvider>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1 },
  title: { paddingHorizontal: DETAIL_GUTTER, paddingVertical: spacing.md },
  content: { paddingHorizontal: DETAIL_GUTTER, gap: spacing.md },
  controls: { paddingHorizontal: DETAIL_GUTTER },
  search: { paddingHorizontal: DETAIL_GUTTER, paddingBottom: spacing.md },
  note: { paddingVertical: spacing.md, textAlign: 'center' },
  row: { alignItems: 'flex-start' },
  gridRow: { gap: spacing.md },
});
