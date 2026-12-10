import { useState, type ReactElement } from 'react';
import { StyleSheet, View } from 'react-native';
import {
  countLabel,
  Screen,
  useTheme,
  AsyncSection,
  useAnnounceChange,
  SearchBar,
  SortControl,
} from '@shared/ui';
import { useDetailHandoffs, type Navigator } from '@shared/navigation';
import {
  useLibraryPlaylists,
  useLibraryPlayback,
  useLibraryQueuePlayback,
} from '@features/library/view/library/Provider';
import { useLibraryScreenState } from '@features/library/view/library/useScreenState';
import { useLibraryIsEmpty } from '@features/library/view/library/useIsEmpty';
import { useLibrarySearch } from '@features/library/view/library/useSearch';
import { useLibraryTrackSelection } from '@features/library/view/library/useTrackSelection';
import { usePlaylistActions } from '@features/library/view/playlist/useActions';
import { useRetryAcquisition } from '@features/library/view/useRetryAcquisition';
import {
  librarySection,
  playlistSortOf,
  type LibraryChip,
  type SortKey,
} from '@features/library/core/library/view';
import { LibraryChips } from '@features/library/view/library/Chips';
import {
  LibraryHeader,
  LibraryNoResults,
  LibraryEmptyScreen,
  LibraryErrorScreen,
  LibrarySkeletonScreen,
} from '@features/library/view/library/StateScreens';
import { TrackSelectionOverlay } from '@features/library/view/track/Overlay';
import { libraryNavigation } from '@features/library/view/library/navigation';

const DEFAULT_SORTS: Record<LibraryChip, SortKey> = {
  playlists: 'recent',
  tracks: 'recent',
  albums: 'az',
  artists: 'az',
};

interface LibraryScreenProps {
  navigator: Navigator;
}

export function LibraryScreen({ navigator }: LibraryScreenProps): ReactElement {
  const theme = useTheme();
  const [chip, setChip] = useState<LibraryChip>('playlists');
  const [sortByChip, setSortByChip] = useState<Record<LibraryChip, SortKey>>(DEFAULT_SORTS);
  const pl = usePlaylistActions(playlistSortOf(sortByChip.playlists));
  const { AddToPlaylistSheet, CreatePlaylistModal } = useLibraryPlaylists();
  const search = useLibrarySearch();
  const navigation = libraryNavigation(navigator, useDetailHandoffs());
  const retryMutation = useRetryAcquisition('library_row');
  const playback = useLibraryPlayback();
  const queue = useLibraryQueuePlayback();

  const [searchFocused, setSearchFocused] = useState(false);

  const libraryIsEmpty = useLibraryIsEmpty();

  const trackSelection = useLibraryTrackSelection({ queue, navigation, pl });

  const { active, hasPlaylists, selectionOverlay, addSheet } = useLibraryScreenState({
    chip,
    sortByChip,
    query: search.query,
    pl,
    navigation,
    trackSelection,
    queue,
    playback,
    retryMutation,
  });

  const sortKey = sortByChip[chip];
  function setSort(key: SortKey): void {
    setSortByChip((prev) => ({ ...prev, [chip]: key }));
  }

  useAnnounceChange(search.hasQuery ? `${active.count} ${countLabel(active.count, 'result')}` : '');

  const section = librarySection({
    isLoading: active.isLoading,
    error: active.error,
    count: active.count,
    showEmpty: !search.hasQuery && !hasPlaylists && libraryIsEmpty,
  });

  return (
    <AsyncSection
      view={section}
      skeleton={() => <LibrarySkeletonScreen />}
      error={() => <LibraryErrorScreen error={active.error} onRetry={active.onRetry} />}
      empty={() => <LibraryEmptyScreen onDiscover={() => navigator.push('/discover')} />}
    >
      <Screen>
        <LibraryHeader />
        <SearchBar
          value={search.inputValue}
          onChangeText={search.onChangeText}
          onSubmitEditing={search.onSubmit}
          onClear={search.onClear}
          onFocus={() => setSearchFocused(true)}
          onBlur={() => setSearchFocused(false)}
          focused={searchFocused}
          placeholder="Search your library"
          testID="library-search-input"
          theme={theme}
        />
        <LibraryChips value={chip} onChange={setChip} />
        <SortControl
          count={active.count}
          noun={active.noun}
          sortKey={sortKey}
          options={active.options}
          onSortChange={setSort}
          action="library.sort.open"
          testID="library-sort"
        />
        <View style={styles.body}>
          {search.hasQuery && active.count === 0 ? (
            <LibraryNoResults query={search.query} onClear={search.onClear} />
          ) : (
            active.content
          )}
        </View>

        <CreatePlaylistModal
          visible={pl.createModalVisible}
          onClose={() => pl.setCreateModalVisible(false)}
          onCreate={pl.createPlaylist}
          loading={pl.createLoading}
        />
        <AddToPlaylistSheet {...addSheet} />

        <TrackSelectionOverlay {...selectionOverlay} />
      </Screen>
    </AsyncSection>
  );
}

const styles = StyleSheet.create({
  body: { flex: 1 },
});
