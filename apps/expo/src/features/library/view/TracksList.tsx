import type { ReactElement } from 'react';
import { ActivityIndicator, FlatList, StyleSheet, type ListRenderItemInfo } from 'react-native';
import { Shuffle } from 'lucide-react-native';
import type { TrackId } from '@shared/catalog';
import type { TrackRowData } from '@features/library/core/library/rows';
import {
  Tappable,
  Text,
  PRESSED_STYLE,
  spacing,
  useWideWebLayout,
  useTheme,
  pillPaddingVertical,
  radius,
} from '@shared/ui';
import type { MenuAnchor } from '@shared/ui';
import type { TrackRowHandlers } from '@features/library/view/trackRowHandlers';
import type { Selection } from '@features/library/view/useSelection';
import { LibraryEmptyMessage, ListPagingFooter } from '@features/library/view/library/ListParts';
import { listContent } from '@features/library/view/listContentStyles';
import { LibraryRow } from '@features/library/view/library/row/Row';
import { WideTrackHeader } from '@features/library/view/WideTrackHeader';
import type { ListPaging, ListRefresh } from '@features/library/core/library/view';
import { canRetry, isReady } from '@shared/catalog';
interface TracksListHeaderProps {
  isWide: boolean;
  showShuffle: boolean;
  onShuffleAll: (() => void) | undefined;
  shuffleBusy: boolean;
}

function TracksListHeader(props: TracksListHeaderProps): ReactElement {
  const { isWide, showShuffle, onShuffleAll, shuffleBusy } = props;
  return (
    <>
      {showShuffle && onShuffleAll != null ? (
        <ShuffleAllButton onPress={onShuffleAll} busy={shuffleBusy} />
      ) : null}
      {isWide && showShuffle ? <WideTrackHeader /> : null}
    </>
  );
}

interface TracksListProps extends TrackRowHandlers {
  tracks: readonly TrackRowData[];
  emptyLabel: string;
  refresh: ListRefresh;
  paging?: ListPaging;
  onShuffleAll?: () => void;
  shuffleBusy?: boolean;
  selection?: Selection;
}

interface ShuffleAllIconProps {
  busy: boolean;
}

function ShuffleAllIcon({ busy }: ShuffleAllIconProps): ReactElement {
  const theme = useTheme();
  if (busy) return <ActivityIndicator testID="library-shuffle-all-busy" size="small" />;
  return <Shuffle size={16} color={theme.color.textPrimary} />;
}

const shuffleAllStatic = {
  action: 'library.shuffle_all',
  testID: 'library-shuffle-all',
  accessibilityRole: 'button',
  accessibilityLabel: 'Shuffle whole library',
  accessibilityHint: 'Plays every track in your library in random order',
} as const;

function shuffleAllProps(onPress: () => void, busy: boolean) {
  return { ...shuffleAllStatic, onPress, disabled: busy, accessibilityState: { busy } };
}

interface PressState {
  pressed: boolean;
}

function useShuffleAllStyle() {
  const theme = useTheme();
  const colors = { backgroundColor: theme.color.surface1, borderColor: theme.color.border };
  return ({ pressed }: PressState) => [styles.shuffleAll, colors, pressed ? PRESSED_STYLE : null];
}

interface ShuffleAllButtonProps {
  onPress: () => void;
  busy: boolean;
}

function ShuffleAllButton({ onPress, busy }: ShuffleAllButtonProps): ReactElement {
  const style = useShuffleAllStyle();
  return (
    <Tappable {...shuffleAllProps(onPress, busy)} style={style}>
      <ShuffleAllIcon busy={busy} />
      <Text variant="label">Shuffle all</Text>
    </Tappable>
  );
}

interface TrackRowProps {
  track: TrackRowData;
  handlers: TrackRowHandlers;
  selection: Selection | undefined;
}

function trackCallbacks(track: TrackRowData, handlers: TrackRowHandlers) {
  const { onPlay, onPress, onMore, onRetry } = handlers;
  function play() {
    onPlay(track.id);
  }
  function retry() {
    onRetry(track.id);
  }
  function press() {
    onPress(track.id);
  }
  function more(anchor: MenuAnchor) {
    onMore(track.id, anchor);
  }
  return { play, retry, press, more };
}

type TrackCallbacks = ReturnType<typeof trackCallbacks>;

function rowCallbackProps(track: TrackRowData, calls: TrackCallbacks) {
  return {
    ...(isReady(track.status) ? { onPlay: calls.play } : null),
    ...(canRetry(track.status) ? { onRetry: calls.retry } : null),
    onPress: calls.press,
    onMore: calls.more,
  };
}

function browsingRowProps(
  trackId: TrackId,
  begin: Selection['begin'] | undefined,
  toggle: Selection['toggle'] | undefined,
) {
  if (begin == null || toggle == null) return null;
  return { onLongPress: () => begin(trackId), selectable: undefined };
}

function selectingRowProps(
  trackId: TrackId,
  begin: Selection['begin'] | undefined,
  toggle: Selection['toggle'] | undefined,
  selected: boolean | undefined,
) {
  if (begin == null || toggle == null) return null;
  return {
    onLongPress: () => begin(trackId),
    selectable: { selected: selected === true, onToggle: () => toggle(trackId) },
  };
}

function rowActionProps(track: TrackRowData, handlers: TrackRowHandlers) {
  return rowCallbackProps(track, trackCallbacks(track, handlers));
}

function rowStatusProps(track: TrackRowData, handlers: TrackRowHandlers) {
  return { retrying: handlers.isRetrying(track.id), isPlaying: handlers.isPlaying(track.id) };
}

interface SelectableTrackRowProps {
  track: TrackRowData;
  handlers: TrackRowHandlers;
  begin: Selection['begin'] | undefined;
  toggle: Selection['toggle'] | undefined;
  selecting: boolean | undefined;
  selected: boolean | undefined;
}

function SelectableTrackRow({
  track,
  handlers,
  begin,
  toggle,
  selecting,
  selected,
}: SelectableTrackRowProps): ReactElement {
  const actions = rowActionProps(track, handlers);
  const selection =
    selecting === true
      ? selectingRowProps(track.id, begin, toggle, selected)
      : browsingRowProps(track.id, begin, toggle);
  return (
    <LibraryRow track={track} {...actions} {...selection} {...rowStatusProps(track, handlers)} />
  );
}

function TrackRow({ track, handlers, selection }: TrackRowProps): ReactElement {
  return (
    <SelectableTrackRow
      track={track}
      handlers={handlers}
      begin={selection?.begin}
      toggle={selection?.toggle}
      selecting={selection?.active}
      selected={selection?.has(track.id)}
    />
  );
}

export function TracksList({
  tracks,
  emptyLabel,
  refresh,
  onPlay,
  onPress,
  onMore,
  onRetry,
  isRetrying,
  isPlaying,
  paging,
  onShuffleAll,
  shuffleBusy = false,
  selection,
}: TracksListProps): ReactElement {
  const isWide = useWideWebLayout();
  const handlers: TrackRowHandlers = { onPlay, onPress, onMore, onRetry, isRetrying, isPlaying };
  function renderItem({ item }: ListRenderItemInfo<TrackRowData>): ReactElement {
    return <TrackRow track={item} handlers={handlers} selection={selection} />;
  }
  return (
    <FlatList
      testID="library-tracks-list"
      data={tracks}
      keyExtractor={(t) => t.id}
      showsVerticalScrollIndicator={false}
      onRefresh={refresh.onRefresh}
      refreshing={refresh.refreshing}
      onEndReached={paging?.onEndReached}
      onEndReachedThreshold={0.5}
      ListHeaderComponent={
        <TracksListHeader
          isWide={isWide}
          showShuffle={tracks.length > 0}
          onShuffleAll={onShuffleAll}
          shuffleBusy={shuffleBusy}
        />
      }
      ListFooterComponent={<ListPagingFooter paging={paging} />}
      contentContainerStyle={tracks.length === 0 ? listContent.empty : listContent.padded}
      ListEmptyComponent={<LibraryEmptyMessage label={emptyLabel} />}
      renderItem={renderItem}
    />
  );
}

const styles = StyleSheet.create({
  shuffleAll: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'center',
    gap: spacing.xs,
    paddingVertical: pillPaddingVertical,
    marginBottom: spacing.sm,
    borderRadius: radius.full,
    borderWidth: 1,
  },
});
