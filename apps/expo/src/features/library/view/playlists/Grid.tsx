import type { ReactElement } from 'react';
import { StyleSheet, View, type ListRenderItemInfo } from 'react-native';
import type { PlaylistId } from '@shared/catalog';
import type { PlaylistTileData } from '@features/library/core/library/rows';
import { countLabel, Tappable, Text, PRESSED_STYLE, radius, spacing, useTheme } from '@shared/ui';
import { LibraryGrid } from '@features/library/view/library/Grid';
import { PlaylistCover } from '@features/library/view/playlist/Cover';
import { useLibraryGridLayout } from '@features/library/view/library/useGridLayout';
import type { ListPaging, ListRefresh } from '@features/library/core/library/view';

type Cell = { kind: 'create' } | { kind: 'playlist'; playlist: PlaylistTileData };

interface PlaylistsGridProps {
  playlists: readonly PlaylistTileData[];
  refresh: ListRefresh;
  onPlaylistPress: (playlistId: PlaylistId) => void;
  onCreatePress: () => void;
  paging?: ListPaging;
}

export function PlaylistsGrid({
  playlists,
  refresh,
  onPlaylistPress,
  onCreatePress,
  paging,
}: PlaylistsGridProps): ReactElement {
  const theme = useTheme();
  const { columns, cellSize: coverSize, onLayout } = useLibraryGridLayout('cover');

  const cells: Cell[] = [
    { kind: 'create' },
    ...playlists.map((playlist) => ({ kind: 'playlist' as const, playlist })),
  ];

  function renderItem({ item }: ListRenderItemInfo<Cell>): ReactElement {
    if (item.kind === 'create') {
      return (
        <Tappable
          action="library.playlist.create"
          testID="library-create-playlist"
          onPress={onCreatePress}
          style={({ pressed }) => [styles.cell, pressed ? PRESSED_STYLE : null]}
          accessibilityRole="button"
          accessibilityLabel="Create new playlist"
        >
          <View
            style={[
              styles.createCover,
              {
                width: coverSize,
                height: coverSize,
                backgroundColor: theme.color.surface2,
                borderColor: theme.color.border,
              },
            ]}
          >
            <Text variant="displayL" tone="tertiary">
              +
            </Text>
          </View>
          <Text variant="label" tone="secondary" numberOfLines={1}>
            New Playlist
          </Text>
        </Tappable>
      );
    }
    const { playlist } = item;
    return (
      <Tappable
        action="library.playlist.open"
        testID={`library-playlist-${playlist.id}`}
        onPress={() => onPlaylistPress(playlist.id)}
        style={({ pressed }) => [styles.cell, pressed ? PRESSED_STYLE : null]}
        accessibilityRole="button"
        accessibilityLabel={`${playlist.name}, ${playlist.trackCount} tracks`}
      >
        <PlaylistCover artworkUrls={playlist.previewArtworkUrls} size={coverSize} />
        <Text variant="label" numberOfLines={1} style={styles.name}>
          {playlist.name}
        </Text>
        <Text variant="caption" tone="secondary" numberOfLines={1}>
          {playlist.trackCount} {countLabel(playlist.trackCount, 'track')}
        </Text>
      </Tappable>
    );
  }

  return (
    <LibraryGrid
      testID="library-playlists-grid"
      data={cells}
      keyExtractor={(item) => (item.kind === 'create' ? 'create' : item.playlist.id)}
      columns={columns}
      onLayout={onLayout}
      refresh={refresh}
      paging={paging}
      renderItem={renderItem}
    />
  );
}

const styles = StyleSheet.create({
  cell: { flex: 1, marginBottom: spacing.lg },
  name: { marginTop: spacing.xs },
  createCover: {
    borderRadius: radius.sm,
    borderWidth: 1,
    borderStyle: 'dashed',
    alignItems: 'center',
    justifyContent: 'center',
  },
});
