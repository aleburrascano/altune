import type { ComponentProps, ReactElement } from 'react';
import { ActivityIndicator, FlatList, StyleSheet, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import type { TrackId } from '@shared/catalog';
import type { TrackRowData } from '@features/library/core/library/rows';
import { Text, spacing, useTheme, type Theme, ModalFrame, SearchBar } from '@shared/ui';
import type { Selection } from '@features/library/view/useSelection';
import {
  AddTracksHeader,
  AlreadyAddedRow,
  ConfirmButton,
  SelectAllButton,
} from '@features/library/view/add/Controls';
import { LibraryRow } from '@features/library/view/library/row/Row';
import {
  useAddableTracks,
  type AddableTracksState,
  type SearchApi,
} from '@features/library/view/useAddableTracks';

interface AddTracksToPlaylistModalProps {
  visible: boolean;
  playlistName: string;
  existingTrackIds: readonly TrackId[];
  adding: boolean;
  onAdd: (trackIds: readonly TrackId[]) => void;
  onClose: () => void;
}

interface SectionProps {
  props: AddTracksToPlaylistModalProps;
  state: AddableTracksState;
}

const SEARCH_BAR_CONFIG = {
  testID: 'add-tracks-search',
  placeholder: 'Search your library',
} as const;
const TRACK_LIST_CONFIG = {
  keyExtractor: (t: TrackRowData) => t.id,
  onEndReachedThreshold: 0.5,
  keyboardShouldPersistTaps: 'handled' as const,
};
const MODAL_TEST_ID = 'add-tracks-modal';

function useScreenStyle() {
  const theme = useTheme();
  const insets = useSafeAreaInsets();
  return [styles.screen, { backgroundColor: theme.color.canvas, paddingTop: insets.top }];
}

function useFooterStyle() {
  const theme = useTheme();
  const insets = useSafeAreaInsets();
  return [
    styles.footer,
    { borderTopColor: theme.color.border, paddingBottom: insets.bottom + spacing.md },
  ];
}

function searchBarProps(search: SearchApi, theme: Theme): ComponentProps<typeof SearchBar> {
  return {
    ...SEARCH_BAR_CONFIG,
    value: search.inputValue,
    onChangeText: search.onChangeText,
    onSubmitEditing: search.onSubmit,
    onClear: search.onClear,
    theme,
  };
}

function AddTracksTopBar({ props, state }: SectionProps): ReactElement {
  return (
    <>
      <AddTracksHeader playlistName={props.playlistName} onBack={state.close} />
      <View style={styles.search}>
        <SearchBar {...searchBarProps(state.search, useTheme())} />
      </View>
    </>
  );
}

function LoadingSpinner(): ReactElement {
  return (
    <View style={styles.center}>
      <ActivityIndicator testID="add-tracks-loading" />
    </View>
  );
}

interface EmptyResultsProps {
  hasQuery: boolean;
}

function EmptyResults({ hasQuery }: EmptyResultsProps): ReactElement {
  return (
    <View style={styles.center}>
      <Text variant="label" tone="secondary">
        {hasQuery ? 'No tracks match that search' : 'No tracks in your library yet'}
      </Text>
    </View>
  );
}

type LibraryRowProps = ComponentProps<typeof LibraryRow>;

function libraryRowProps(item: TrackRowData, selection: Selection): LibraryRowProps {
  return {
    track: item,
    onPress: () => selection.toggle(item.id),
    onMore: () => selection.toggle(item.id),
    selectable: { selected: selection.has(item.id), onToggle: () => selection.toggle(item.id) },
  };
}

interface TrackRowItem {
  item: TrackRowData;
}

function renderTrackRow(existing: Set<TrackId>, selection: Selection) {
  function renderItem({ item }: TrackRowItem): ReactElement {
    if (existing.has(item.id)) return <AlreadyAddedRow title={item.title} />;
    return <LibraryRow {...libraryRowProps(item, selection)} />;
  }
  return renderItem;
}

function trackListProps(state: AddableTracksState) {
  return {
    ...TRACK_LIST_CONFIG,
    renderItem: renderTrackRow(state.existing, state.selection),
    onEndReached: state.onEndReached,
    ListFooterComponent: state.isFetchingNextPage ? (
      <ActivityIndicator style={styles.footerSpinner} />
    ) : null,
    ListEmptyComponent: <EmptyResults hasQuery={state.search.hasQuery} />,
  };
}

interface TracksSectionProps {
  state: AddableTracksState;
}

function TracksSection({ state }: TracksSectionProps): ReactElement {
  if (state.isLoading) return <LoadingSpinner />;
  return <FlatList data={state.rows} {...trackListProps(state)} />;
}

function selectAllHandler(state: AddableTracksState): () => void {
  return () => {
    if (state.allSelected) return state.selection.clear();
    return state.selection.selectAll(state.addableIds);
  };
}

function selectAllProps(state: AddableTracksState): ComponentProps<typeof SelectAllButton> {
  return {
    allSelected: state.allSelected,
    disabled: state.addableIds.length === 0,
    onPress: selectAllHandler(state),
  };
}

type ConfirmUIProps = ComponentProps<typeof ConfirmButton>;

function confirmProps({ props, state }: SectionProps): ConfirmUIProps {
  return {
    playlistName: props.playlistName,
    count: state.selection.count,
    canConfirm: state.canConfirm,
    isEmpty: state.isEmpty,
    adding: props.adding,
    onPress: state.confirm,
  };
}

function ModalFooter({ props, state }: SectionProps): ReactElement {
  return (
    <View style={useFooterStyle()}>
      <SelectAllButton {...selectAllProps(state)} />
      <ConfirmButton {...confirmProps({ props, state })} />
    </View>
  );
}

function ModalContent({ props, state }: SectionProps): ReactElement {
  return (
    <View style={useScreenStyle()}>
      <AddTracksTopBar props={props} state={state} />
      <TracksSection state={state} />
      <ModalFooter props={props} state={state} />
    </View>
  );
}

export function AddTracksToPlaylistModal(props: AddTracksToPlaylistModalProps): ReactElement {
  const state = useAddableTracks(props);
  return (
    <ModalFrame
      testID={MODAL_TEST_ID}
      visible={props.visible}
      variant="sheet"
      onClose={state.close}
      closeAction="library.add_tracks.close"
    >
      <ModalContent props={props} state={state} />
    </ModalFrame>
  );
}

const styles = StyleSheet.create({
  screen: { flex: 1 },
  search: { paddingHorizontal: spacing.lg, paddingBottom: spacing.md },
  center: { paddingTop: spacing['3xl'], alignItems: 'center' },
  footerSpinner: { paddingVertical: spacing.lg },
  footer: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: spacing.lg,
    borderTopWidth: StyleSheet.hairlineWidth,
    paddingHorizontal: spacing.lg,
    paddingTop: spacing.md,
  },
});
