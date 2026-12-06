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
import type { TrackId, TrackResponse } from '@shared/catalog';
import {
  useLibraryPlaylists,
  useLibraryPlayback,
  useLibraryQueuePlayback,
} from '@features/library/view/LibraryProvider';
import { useActiveLibraryView } from '@features/library/view/useActiveLibraryView';
import { useLibraryIsEmpty } from '@features/library/view/useLibraryIsEmpty';
import { useLibrarySearch } from '@features/library/view/useLibrarySearch';
import { useLibraryTrackSelection } from '@features/library/view/useLibraryTrackSelection';
import { usePlaylistActions } from '@features/library/view/usePlaylistActions';
import { useRetryAcquisition } from '@features/library/view/useRetryAcquisition';
import {
  librarySection,
  playlistSortOf,
  type LibraryChip,
  type SortKey,
} from '@features/library/core/libraryView';
import { LibraryChips } from '@features/library/view/LibraryChips';
import {
  LibraryHeader,
  LibraryNoResults,
  LibraryEmptyScreen,
  LibraryErrorScreen,
  LibrarySkeletonScreen,
} from '@features/library/view/LibraryStateScreens';
import { TrackSelectionOverlay } from '@features/library/view/TrackSelectionOverlay';
import { libraryNavigation } from '@features/library/view/libraryNavigation';

const DEFAULT_SORTS: Record<LibraryChip, SortKey> = {
  playlists: 'recent',
  tracks: 'recent',
  albums: 'az',
  artists: 'az',
};

function trackIdsOf(track: TrackResponse | null): TrackId[] {
  if (track == null) return [];
  return [track.id];
}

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

  const { active, tracks, playlists } = useActiveLibraryView(chip, sortByChip, search.query, {
    pl,
    navigation,
    selection: trackSelection.selection,
    queue,
    playback,
    retryMutation,
    onTrackMore: trackSelection.onTrackMore,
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
    showEmpty: !search.hasQuery && playlists.length === 0 && libraryIsEmpty,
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
        <AddToPlaylistSheet
          visible={pl.addToPlaylistTrack != null}
          label={
            pl.addToPlaylistTrack != null
              ? `${pl.addToPlaylistTrack.title} — ${pl.addToPlaylistTrack.artist}`
              : ''
          }
          resolveTrackIds={() => Promise.resolve(trackIdsOf(pl.addToPlaylistTrack))}
          onClose={() => pl.setAddToPlaylistTrack(null)}
        />

        <TrackSelectionOverlay
          controller={trackSelection}
          tracks={tracks}
          barVisible={trackSelection.selection.active && chip === 'tracks'}
        />
      </Screen>
    </AsyncSection>
  );
}

const styles = StyleSheet.create({
  body: { flex: 1 },
});
