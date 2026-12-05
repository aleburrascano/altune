import { useState, type ReactElement } from 'react';
import { StyleSheet } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { LinearGradient } from 'expo-linear-gradient';
import { EllipsisVertical } from 'lucide-react-native';
import { spacing, useTheme, IconButton, ContextMenu } from '@shared/ui';
import { goBackOrToLibrary } from '@features/library/core/libraryRoutes';
import { useLibraryOffline } from '@features/library/view/useLibraryOffline';
import {
  usePlaylistDelete,
  usePlaylistOfflineAction,
} from '@features/library/view/usePlaylistMenu';
import { BackHeader } from '@features/library/view/BackHeader';
import { menuItems, type MenuItems } from '@features/library/view/playlistMenuItems';
import type { DetailProps } from '@features/library/view/playlistDetailTypes';

function PlaylistGradient(): ReactElement {
  const { color } = useTheme();
  return (
    <LinearGradient
      colors={[`${color.accent}30`, `${color.accent}08`, 'transparent']}
      style={styles.gradient}
      pointerEvents="none"
    />
  );
}

interface OptionsButtonProps {
  onPress: () => void;
}

function OptionsButton(props: OptionsButtonProps): ReactElement {
  return (
    <IconButton
      action="library.playlist.options"
      icon={EllipsisVertical}
      size={20}
      onPress={props.onPress}
      accessibilityLabel="Playlist options"
    />
  );
}

interface BackHeaderProps {
  router: DetailProps['router'];
  onOptions: () => void;
}

function PlaylistBackHeader(props: BackHeaderProps): ReactElement {
  function onBack(): void {
    goBackOrToLibrary(props.router);
  }
  return (
    <BackHeader onBack={onBack}>
      <OptionsButton onPress={props.onOptions} />
    </BackHeader>
  );
}

function useMenuItems(props: DetailProps): MenuItems {
  const onDelete = usePlaylistDelete(props.playlistId, props.router);
  const { supported } = useLibraryOffline();
  const offlineAction = usePlaylistOfflineAction(props.playlist.tracks);
  return menuItems(props, onDelete, supported ? offlineAction : null);
}

const TOP_BAR_BUTTON_ROW_HEIGHT = 44;

function useAnchorTop(): number {
  const insets = useSafeAreaInsets();
  return insets.top + spacing.xs + TOP_BAR_BUTTON_ROW_HEIGHT + spacing.xs;
}

interface MenuState {
  visible: boolean;
  onClose: () => void;
}

type MenuProps = DetailProps & MenuState;

function PlaylistMenu(props: MenuProps): ReactElement {
  const anchorTop = useAnchorTop();
  const items = useMenuItems(props);
  const { visible, onClose } = props;
  return <ContextMenu visible={visible} onClose={onClose} anchorTop={anchorTop} items={items} />;
}

export function PlaylistTopBar(props: DetailProps): ReactElement {
  const [visible, setVisible] = useState(false);
  return (
    <>
      <PlaylistGradient />
      <PlaylistBackHeader router={props.router} onOptions={() => setVisible(true)} />
      <PlaylistMenu {...props} visible={visible} onClose={() => setVisible(false)} />
    </>
  );
}

const HERO_BACKDROP_HEIGHT = 350;

const styles = StyleSheet.create({
  gradient: {
    position: 'absolute',
    top: 0,
    left: 0,
    right: 0,
    height: HERO_BACKDROP_HEIGHT,
  },
});
