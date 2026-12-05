import type { ReactNode } from 'react';
import type { StyleProp, ViewStyle } from 'react-native';
import { Pressable, StyleSheet, View } from 'react-native';

import { Text } from '@shared/ui/view/primitives/Text';
import { spacing } from '@shared/ui/core/theme/tokens';
import type { Theme } from '@shared/ui/core/theme/theme';
import { useTheme } from '@shared/ui/view/theme/useTheme';
import { sidebarItemStyle } from '@shared/ui/view/navigation/sidebarItemStyle';
import {
  TAB_ROUTE_INFO_BY_ROUTE,
  TAB_ROUTES,
  type TabIcon,
  type TabRoute,
  type TabRouteInfo,
} from '@shared/ui/view/navigation/tabRoutes';

export interface SidebarProps {
  activeRoute: string;
  onNavigate: (route: TabRoute) => void;
  playlists?: ReactNode;
}

function sidebarStyle(theme: Theme): StyleProp<ViewStyle> {
  return [
    styles.sidebar,
    { backgroundColor: theme.color.canvas, borderRightColor: theme.color.border },
  ];
}

interface SidebarItemPropsInput {
  theme: Theme;
  route: TabRoute;
  label: string;
  active: boolean;
  onPress: () => void;
}

function sidebarItemProps({ theme, route, label, active, onPress }: SidebarItemPropsInput) {
  return {
    testID: `sidebar-item-${route}`,
    onPress,
    accessibilityRole: 'button' as const,
    accessibilityLabel: label,
    accessibilityState: { selected: active },
    style: sidebarItemStyle(theme, active ? 'active' : 'idle'),
  };
}

interface SidebarItemLabelProps {
  Icon: TabIcon;
  label: string;
  color: string;
}

function SidebarItemLabel({ Icon, label, color }: SidebarItemLabelProps) {
  return (
    <>
      <Icon size={20} color={color} />
      <Text variant="body" style={{ color, marginLeft: spacing.sm }}>
        {label}
      </Text>
    </>
  );
}

interface SidebarItemProps {
  route: TabRoute;
  label: string;
  Icon: TabIcon;
  active: boolean;
  onPress: () => void;
}

function SidebarItem({ route, label, Icon, active, onPress }: SidebarItemProps) {
  const theme = useTheme();
  const color = active ? theme.color.accent : theme.color.textSecondary;
  return (
    <Pressable {...sidebarItemProps({ theme, route, label, active, onPress })}>
      <SidebarItemLabel Icon={Icon} label={label} color={color} />
    </Pressable>
  );
}

interface SidebarRouteProps {
  info: TabRouteInfo;
  active: boolean;
  onPress: () => void;
  playlists?: ReactNode;
}

interface SidebarPlaylistsSlotProps {
  show: boolean;
  children?: ReactNode;
}

function SidebarPlaylistsSlot({ show, children }: SidebarPlaylistsSlotProps) {
  if (!show) return null;
  return (
    <View testID="sidebar-playlists" style={styles.playlists}>
      {children}
    </View>
  );
}

function sidebarItemPropsFrom(info: TabRouteInfo, active: boolean, onPress: () => void) {
  return { route: info.route, label: info.label, Icon: info.Icon, active, onPress };
}

function SidebarRoute({ info, active, onPress, playlists }: SidebarRouteProps) {
  return (
    <View testID={`sidebar-route-${info.route}`}>
      <SidebarItem {...sidebarItemPropsFrom(info, active, onPress)} />
      <SidebarPlaylistsSlot show={info.route === 'library'}>{playlists}</SidebarPlaylistsSlot>
    </View>
  );
}

interface RenderSidebarRouteArgs {
  route: TabRoute;
  activeRoute: string;
  onNavigate: (route: TabRoute) => void;
  playlists?: ReactNode;
}

function renderSidebarRoute({ route, activeRoute, onNavigate, playlists }: RenderSidebarRouteArgs) {
  function onPress() {
    onNavigate(route);
  }
  const info = TAB_ROUTE_INFO_BY_ROUTE[route];
  return (
    <SidebarRoute
      key={route}
      info={info}
      active={activeRoute === route}
      onPress={onPress}
      playlists={playlists}
    />
  );
}

export function Sidebar({ activeRoute, onNavigate, playlists }: SidebarProps) {
  const theme = useTheme();
  return (
    <View testID="sidebar" style={sidebarStyle(theme)}>
      {TAB_ROUTES.map((route) => renderSidebarRoute({ route, activeRoute, onNavigate, playlists }))}
    </View>
  );
}

const SIDEBAR_WIDTH = 240;

const styles = StyleSheet.create({
  sidebar: {
    width: SIDEBAR_WIDTH,
    borderRightWidth: StyleSheet.hairlineWidth,
    paddingTop: spacing.lg,
    paddingHorizontal: spacing.sm,
  },
  playlists: {
    marginBottom: spacing.md,
    marginLeft: spacing.lg,
  },
});
