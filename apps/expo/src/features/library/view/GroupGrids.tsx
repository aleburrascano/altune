import type { ReactElement } from 'react';
import type { ListRenderItemInfo } from 'react-native';
import { StyleSheet, View } from 'react-native';
import { Image as ExpoImage } from 'expo-image';
import { Text, PRESSED_STYLE, radius, spacing, useTheme, Tappable } from '@shared/ui';
import type { AlbumTileData, ArtistTileData } from '@features/library/core/library/rows';
import { LibraryGrid } from '@features/library/view/library/Grid';
import { useLibraryGridLayout, GRID_GAP } from '@features/library/view/library/useGridLayout';
import type { ListPaging, ListRefresh } from '@features/library/core/library/view';

interface AlbumsGridProps {
  albums: readonly AlbumTileData[];
  emptyLabel: string;
  refresh: ListRefresh;
  onAlbumPress: (albumKey: string) => void;
  paging?: ListPaging;
}

interface AlbumTileProps {
  album: AlbumTileData;
  onPress: (albumKey: string) => void;
}

interface PressState {
  pressed: boolean;
}

function albumTileStyle({ pressed }: PressState) {
  return [styles.gridItem, pressed ? PRESSED_STYLE : null];
}

interface AlbumCoverProps {
  uri: AlbumTileData['artworkUrl'];
}

function AlbumCover({ uri }: AlbumCoverProps): ReactElement {
  const theme = useTheme();
  const background = { backgroundColor: theme.color.surface2 };
  return (
    <View style={[styles.cover, background]}>
      {uri != null ? <ExpoImage source={{ uri }} {...coverImageProps} /> : null}
    </View>
  );
}

interface AlbumCaptionProps {
  album: AlbumTileData;
}

function AlbumCaption({ album }: AlbumCaptionProps): ReactElement {
  const year = album.year != null ? ` · ${album.year}` : '';
  return (
    <>
      <Text {...albumTitleProps}>{album.album}</Text>
      <Text {...albumSubtitleProps}>{`${album.artist}${year}`}</Text>
    </>
  );
}

function albumTileProps(album: AlbumTileData, onPress: () => void) {
  return {
    testID: `library-album-${album.key}`,
    accessibilityRole: 'button',
    accessibilityLabel: `${album.album} by ${album.artist}`,
    onPress,
  } as const;
}

function AlbumTile({ album, onPress }: AlbumTileProps): ReactElement {
  function press() {
    onPress(album.key);
  }
  return (
    <Tappable action="library.album.open" {...albumTileProps(album, press)} style={albumTileStyle}>
      <AlbumCover uri={album.artworkUrl} />
      <AlbumCaption album={album} />
    </Tappable>
  );
}

export function AlbumsGrid({
  albums,
  emptyLabel,
  refresh,
  onAlbumPress,
  paging,
}: AlbumsGridProps): ReactElement {
  const { columns, onLayout } = useLibraryGridLayout('cover');
  function renderItem({ item }: ListRenderItemInfo<AlbumTileData>): ReactElement {
    return <AlbumTile album={item} onPress={onAlbumPress} />;
  }
  return (
    <LibraryGrid
      testID="library-albums-grid"
      data={albums}
      keyExtractor={(a) => a.key}
      columns={columns}
      onLayout={onLayout}
      refresh={refresh}
      emptyLabel={emptyLabel}
      paging={paging}
      renderItem={renderItem}
    />
  );
}

const styles = StyleSheet.create({
  gridItem: { flex: 1, marginBottom: spacing.lg },
  cover: {
    width: '100%',
    aspectRatio: 1,
    borderRadius: radius.sm,
    overflow: 'hidden',
  },
  coverImage: { width: '100%', height: '100%' },
});

const coverImageProps = { style: styles.coverImage, contentFit: 'cover' } as const;
const albumTitleProps = { variant: 'label', numberOfLines: 1 } as const;
const albumSubtitleProps = { variant: 'caption', tone: 'secondary', numberOfLines: 1 } as const;

interface ArtistsGridProps {
  artists: readonly ArtistTileData[];
  emptyLabel: string;
  refresh: ListRefresh;
  onArtistPress: (artistKey: string) => void;
  paging?: ListPaging;
}

const AVATAR_SIZE = 100;

interface ArtistTileProps {
  artist: ArtistTileData;
  onPress: (artistKey: string) => void;
}

interface ArtistAvatarProps {
  uri: ArtistTileData['artworkUrl'];
}

function ArtistAvatar({ uri }: ArtistAvatarProps): ReactElement {
  const theme = useTheme();
  const background = { backgroundColor: theme.color.surface2 };
  return (
    <View style={[artistStyles.avatar, background]}>
      {uri != null ? <ExpoImage source={{ uri }} {...avatarImageProps} /> : null}
    </View>
  );
}

function artistTileProps(artist: ArtistTileData, onPress: () => void) {
  return {
    testID: `library-artist-${artist.key}`,
    style: artistStyles.gridItem,
    accessibilityRole: 'button',
    accessibilityLabel: artist.artist,
    onPress,
  } as const;
}

function ArtistTile({ artist, onPress }: ArtistTileProps): ReactElement {
  function press() {
    onPress(artist.key);
  }
  return (
    <Tappable action="library.artist.open" {...artistTileProps(artist, press)}>
      <ArtistAvatar uri={artist.artworkUrl} />
      <Text {...artistNameProps}>{artist.artist}</Text>
    </Tappable>
  );
}

export function ArtistsGrid({
  artists,
  emptyLabel,
  refresh,
  onArtistPress,
  paging,
}: ArtistsGridProps): ReactElement {
  const { columns, onLayout } = useLibraryGridLayout('avatar');
  function renderItem({ item }: ListRenderItemInfo<ArtistTileData>): ReactElement {
    return <ArtistTile artist={item} onPress={onArtistPress} />;
  }
  return (
    <LibraryGrid
      testID="library-artists-grid"
      data={artists}
      keyExtractor={(a) => a.key}
      columns={columns}
      onLayout={onLayout}
      columnWrapperStyle={artistStyles.gridRow}
      refresh={refresh}
      emptyLabel={emptyLabel}
      paging={paging}
      renderItem={renderItem}
    />
  );
}

const artistStyles = StyleSheet.create({
  gridRow: { gap: GRID_GAP, justifyContent: 'flex-start' },
  gridItem: { alignItems: 'center', marginBottom: spacing.lg, width: AVATAR_SIZE + spacing.sm },
  avatar: {
    width: AVATAR_SIZE,
    height: AVATAR_SIZE,
    borderRadius: radius.full,
    overflow: 'hidden',
  },
  avatarImage: { width: AVATAR_SIZE, height: AVATAR_SIZE },
  name: { textAlign: 'center', marginTop: spacing.xs, width: AVATAR_SIZE },
});

const avatarImageProps = { style: artistStyles.avatarImage, contentFit: 'cover' } as const;
const artistNameProps = {
  variant: 'caption',
  numberOfLines: 1,
  style: artistStyles.name,
} as const;
