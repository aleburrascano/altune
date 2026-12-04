import type { ReactElement } from 'react';
import type { ListRenderItemInfo } from 'react-native';
import { StyleSheet, View } from 'react-native';
import { Image as ExpoImage } from 'expo-image';
import { Text, PRESSED_STYLE, radius, spacing, useTheme, Tappable } from '@shared/ui';
import type { AlbumGroup, ArtistGroup } from '@features/library/core/libraryGroups';
import { LibraryGrid } from '@features/library/view/LibraryGrid';
import { useLibraryGridLayout, GRID_GAP } from '@features/library/view/useLibraryGridLayout';
import type { ListPaging, ListRefresh } from '@features/library/core/libraryView';

interface AlbumsGridProps {
  albums: readonly AlbumGroup[];
  emptyLabel: string;
  refresh: ListRefresh;
  onAlbumPress: (album: AlbumGroup) => void;
  paging?: ListPaging;
}

interface AlbumTileProps {
  album: AlbumGroup;
  onPress: (album: AlbumGroup) => void;
}

interface PressState {
  pressed: boolean;
}

function albumTileStyle({ pressed }: PressState) {
  return [styles.gridItem, pressed ? PRESSED_STYLE : null];
}

interface AlbumCoverProps {
  uri: AlbumGroup['artwork_url'];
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
  album: AlbumGroup;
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

function albumTileProps(album: AlbumGroup, onPress: () => void) {
  return {
    testID: `library-album-${album.key}`,
    accessibilityRole: 'button',
    accessibilityLabel: `${album.album} by ${album.artist}`,
    onPress,
  } as const;
}

function AlbumTile({ album, onPress }: AlbumTileProps): ReactElement {
  function press() {
    onPress(album);
  }
  return (
    <Tappable action="library.album.open" {...albumTileProps(album, press)} style={albumTileStyle}>
      <AlbumCover uri={album.artwork_url} />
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
  function renderItem({ item }: ListRenderItemInfo<AlbumGroup>): ReactElement {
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
  artists: readonly ArtistGroup[];
  emptyLabel: string;
  refresh: ListRefresh;
  onArtistPress: (artist: ArtistGroup) => void;
  paging?: ListPaging;
}

const AVATAR_SIZE = 100;

interface ArtistTileProps {
  artist: ArtistGroup;
  onPress: (artist: ArtistGroup) => void;
}

interface ArtistAvatarProps {
  uri: ArtistGroup['artwork_url'];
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

function artistTileProps(artist: ArtistGroup, onPress: () => void) {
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
    onPress(artist);
  }
  return (
    <Tappable action="library.artist.open" {...artistTileProps(artist, press)}>
      <ArtistAvatar uri={artist.artwork_url} />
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
  function renderItem({ item }: ListRenderItemInfo<ArtistGroup>): ReactElement {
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
