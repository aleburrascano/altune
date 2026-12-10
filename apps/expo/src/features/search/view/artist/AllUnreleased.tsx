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
import type { DetailHandoff, Navigator } from '@shared/navigation';

import type { UnreleasedSort } from '@features/search/core/viewFilter';
import { MAX_QUERY_LENGTH } from '@features/search/core/searchPaging';
import { DetailHandoffProvider } from '@features/search/view/detail/useHandoff';
import { DetailNavigatorProvider } from '@features/search/view/detail/NavigatorProvider';
import {
  isWhat,
  isWhere,
  useUnreleasedAllState,
  type UnreleasedAllState,
} from '@features/search/view/unreleased/useAllState';
import {
  DETAIL_GUTTER,
  RELATED_CARD_WIDTH,
  cardColumnsFor,
} from '@features/search/view/detailStyles';
import { FilterChips } from '@features/search/view/DiscographySections';
import { AlbumCardsSkeleton } from '@features/search/view/detail/Skeleton';
import { SectionError } from '@features/search/view/Section';
import { UnreleasedRow } from '@features/search/view/artist/Unreleased';
import type { UnreleasedRowModel } from '@features/search/view/unreleasedRows';

interface RowInfo {
  item: UnreleasedRowModel;
}
interface RetryProps {
  onRetry: () => void;
}
interface StateProps {
  state: UnreleasedAllState;
}
interface QueryProps {
  query: string;
}
type ListProps = StateProps & QueryProps;
interface ScreenProps {
  handoff: DetailHandoff;
  navigator: Navigator;
  where?: string | undefined;
}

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

function rowKey(row: UnreleasedRowModel): string {
  return row.key;
}

function renderRow({ item }: RowInfo): ReactElement {
  return (
    <View style={styles.row}>
      <UnreleasedRow row={item} />
    </View>
  );
}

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

function listExtras({ state, query }: ListProps) {
  return {
    ListEmptyComponent: state.isPending ? null : <EmptyNote query={query} />,
    ListFooterComponent: state.isPending ? <StillFinding /> : null,
    contentContainerStyle: styles.content,
  };
}

function listProps(props: ListProps) {
  return {
    testID: 'detail-unreleased-all-list',
    data: props.state.rows,
    keyExtractor: rowKey,
    renderItem: renderRow,
    initialNumToRender: INITIAL_ROWS_RENDERED,
    ...listExtras(props),
  };
}

const SIDE_GUTTERS = DETAIL_GUTTER + DETAIL_GUTTER;

function gridProps(columns: number) {
  return { numColumns: columns, columnWrapperStyle: columns > 1 ? styles.gridRow : undefined };
}

function UnreleasedList(props: ListProps): ReactElement {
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

type RecordUserAction = Telemetry['recordUserAction'];

function recordSortPick(recordUserAction: RecordUserAction, key: UnreleasedSort): void {
  recordUserAction({ action: `search.detail.unreleased.sort.${key}`, outcome: 'tapped' });
}

function sortPicker(recordUserAction: RecordUserAction, state: UnreleasedAllState) {
  return (key: UnreleasedSort): void => {
    recordSortPick(recordUserAction, key);
    state.setSort(key);
  };
}

function sortProps(recordUserAction: RecordUserAction, state: UnreleasedAllState) {
  return {
    count: state.rows.length,
    noun: 'track',
    sortKey: state.sort,
    options: SORT_OPTIONS,
    onSortChange: sortPicker(recordUserAction, state),
    ...SORT_IDS,
  };
}

function whereChips(state: UnreleasedAllState) {
  return {
    ...CHIP_IDS,
    groups: state.whereGroups,
    activeType: state.where,
    onSelect: (type: string) => isWhere(type) && state.setWhere(type),
    testIDPrefix: 'detail-unreleased-all-where',
  };
}

function whatChips(state: UnreleasedAllState) {
  return {
    ...CHIP_IDS,
    groups: state.whatGroups,
    activeType: state.what,
    onSelect: (type: string) => isWhat(type) && state.setWhat(type),
    testIDPrefix: 'detail-unreleased-all-what',
  };
}

function ViewControls({ state }: StateProps): ReactElement {
  const { recordUserAction } = useTelemetry();
  return (
    <View style={styles.controls}>
      <SortControl {...sortProps(recordUserAction, state)} />
      <FilterChips {...whereChips(state)} />
      <FilterChips {...whatChips(state)} />
    </View>
  );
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

function LoadedBody({ state, query }: ListProps): ReactElement {
  return (
    <>
      <ViewControls state={state} />
      <UnreleasedList state={state} query={query} />
    </>
  );
}

function BodyStates({ state, query }: ListProps): ReactElement {
  const isEmpty = !state.hasTracks;
  if (isEmpty && state.isLoading) return <AlbumCardsSkeleton />;
  if (isEmpty && state.isFailed) return <UnreleasedFailed onRetry={state.retry} />;
  return <LoadedBody state={state} query={query} />;
}

interface BodyProps {
  handoff: DetailHandoff;
  where?: string | undefined;
}

function UnreleasedAllBody({ handoff, where }: BodyProps): ReactElement {
  const [typed, setTyped] = useState('');
  const query = useDebouncedValue(typed.trim(), SEARCH_DEBOUNCE_MS);
  const state = useUnreleasedAllState(handoff.tapped, where, query);
  const canvas = useTheme().color.canvas;
  return (
    <View style={[styles.screen, { backgroundColor: canvas }]} testID="detail-unreleased-all">
      <ScreenTitle />
      <SearchBox value={typed} onChange={setTyped} />
      <BodyStates state={state} query={query} />
    </View>
  );
}

export function UnreleasedAllScreen({ handoff, navigator, where }: ScreenProps): ReactElement {
  return (
    <DetailNavigatorProvider navigator={navigator}>
      <DetailHandoffProvider value={handoff}>
        <UnreleasedAllBody handoff={handoff} where={where} />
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
