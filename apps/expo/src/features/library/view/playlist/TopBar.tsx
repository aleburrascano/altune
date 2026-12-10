import { useState, type ReactElement } from 'react';
import { StyleSheet } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { LinearGradient } from 'expo-linear-gradient';
import { EllipsisVertical } from 'lucide-react-native';
import { spacing, useTheme, IconButton, ContextMenu } from '@shared/ui';
import { goBackOrToLibrary } from '@features/library/core/library/routes';
import type { Navigator } from '@shared/navigation';
import { BackHeader } from '@features/library/view/BackHeader';
import type { MenuItems } from '@features/library/view/playlist/menuItems';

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
  router: Navigator;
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

const TOP_BAR_BUTTON_ROW_HEIGHT = 44;

function useAnchorTop(): number {
  const insets = useSafeAreaInsets();
  return insets.top + spacing.xs + TOP_BAR_BUTTON_ROW_HEIGHT + spacing.xs;
}

interface MenuProps {
  items: MenuItems;
  visible: boolean;
  onClose: () => void;
}

function PlaylistMenu({ items, visible, onClose }: MenuProps): ReactElement {
  const anchorTop = useAnchorTop();
  return <ContextMenu visible={visible} onClose={onClose} anchorTop={anchorTop} items={items} />;
}

interface PlaylistTopBarProps {
  router: Navigator;
  menuItems: MenuItems;
}

export function PlaylistTopBar({ router, menuItems }: PlaylistTopBarProps): ReactElement {
  const [visible, setVisible] = useState(false);
  return (
    <>
      <PlaylistGradient />
      <PlaylistBackHeader router={router} onOptions={() => setVisible(true)} />
      <PlaylistMenu items={menuItems} visible={visible} onClose={() => setVisible(false)} />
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
