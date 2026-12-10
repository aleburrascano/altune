import { View } from 'react-native';
import type { PlaylistTileData } from '@features/library/core/library/rows';
import type { Navigator } from '@shared/navigation';
import {
  asyncView,
  Text,
  type Theme,
  useTheme,
  sidebarItemStyle,
  Tappable,
  usePressableInteraction,
} from '@shared/ui';
import { useSidebarPlaylists } from '@features/library/view/useSidebarPlaylists';

function sidebarPlaylistRowProps(playlist: PlaylistTileData, onPress: () => void) {
  return {
    action: 'sidebar.playlist.open',
    testID: `sidebar-playlist-${playlist.id}`,
    onPress,
    accessibilityRole: 'link' as const,
    accessibilityLabel: playlist.name,
  };
}

interface SidebarPlaylistLabelProps {
  name: string;
  color: string;
}

function SidebarPlaylistLabel({ name, color }: SidebarPlaylistLabelProps) {
  return (
    <Text variant="label" style={{ color }} numberOfLines={1}>
      {name}
    </Text>
  );
}

interface RowProps {
  playlist: PlaylistTileData;
  navigator: Navigator;
}

function SidebarPlaylistRow({ playlist, navigator }: RowProps) {
  const theme = useTheme();
  function onPress(): void {
    navigator.push(`/library/playlist/${playlist.id}`);
  }
  const { pressableProps } = usePressableInteraction(sidebarItemStyle(theme, 'idle'));
  return (
    <Tappable {...sidebarPlaylistRowProps(playlist, onPress)} {...pressableProps}>
      <SidebarPlaylistLabel name={playlist.name} color={theme.color.textSecondary} />
    </Tappable>
  );
}

function SidebarPlaylistsEmptyHint() {
  const theme = useTheme();
  return (
    <Text
      testID="sidebar-playlists-empty"
      variant="caption"
      style={{ color: theme.color.textTertiary }}
    >
      No playlists yet
    </Text>
  );
}

function SidebarPlaylistsLoadingHint() {
  const theme = useTheme();
  return (
    <Text
      testID="sidebar-playlists-loading"
      variant="caption"
      style={{ color: theme.color.textTertiary }}
    >
      Loading…
    </Text>
  );
}

function sidebarPlaylistsRetryProps(onRetry: () => void, theme: Theme) {
  return {
    action: 'sidebar.playlists.retry',
    testID: 'sidebar-playlists-retry',
    onPress: onRetry,
    accessibilityRole: 'button' as const,
    accessibilityLabel: 'Retry loading playlists',
    style: sidebarItemStyle(theme, 'idle'),
  };
}

interface SidebarPlaylistsRetryButtonProps {
  onRetry: () => void;
  theme: Theme;
}

function SidebarPlaylistsRetryButton({ onRetry, theme }: SidebarPlaylistsRetryButtonProps) {
  return (
    <Tappable {...sidebarPlaylistsRetryProps(onRetry, theme)}>
      <Text variant="caption" style={{ color: theme.color.accent }}>
        Retry
      </Text>
    </Tappable>
  );
}

interface SidebarPlaylistsErrorMessageProps {
  color: string;
}

function SidebarPlaylistsErrorMessage({ color }: SidebarPlaylistsErrorMessageProps) {
  return (
    <Text variant="caption" style={{ color }}>
      Couldn&apos;t load playlists.
    </Text>
  );
}

interface SidebarPlaylistsErrorHintProps {
  onRetry: () => void;
}

function SidebarPlaylistsErrorHint({ onRetry }: SidebarPlaylistsErrorHintProps) {
  const theme = useTheme();
  return (
    <View testID="sidebar-playlists-error">
      <SidebarPlaylistsErrorMessage color={theme.color.textTertiary} />
      <SidebarPlaylistsRetryButton onRetry={onRetry} theme={theme} />
    </View>
  );
}

interface RowsProps {
  playlists: readonly PlaylistTileData[];
  navigator: Navigator;
}

function SidebarPlaylistRows({ playlists, navigator }: RowsProps) {
  return (
    <View>
      {playlists.map((playlist) => (
        <SidebarPlaylistRow key={playlist.id} playlist={playlist} navigator={navigator} />
      ))}
    </View>
  );
}

function sidebarPlaylistsView(
  playlists: readonly PlaylistTileData[],
  isLoading: boolean,
  error: Error | null,
) {
  return asyncView({ isLoading, isError: error != null, isEmpty: playlists.length === 0 });
}

interface SidebarPlaylistsProps {
  navigator: Navigator;
}

export function SidebarPlaylists({ navigator }: SidebarPlaylistsProps) {
  const { playlists, playlistsError, isLoadingPlaylists, refetchPlaylists } = useSidebarPlaylists();
  const view = sidebarPlaylistsView(playlists, isLoadingPlaylists, playlistsError);

  if (view === 'loading') return <SidebarPlaylistsLoadingHint />;
  if (view === 'error') return <SidebarPlaylistsErrorHint onRetry={refetchPlaylists} />;
  if (view === 'empty') return <SidebarPlaylistsEmptyHint />;
  return <SidebarPlaylistRows playlists={playlists} navigator={navigator} />;
}
