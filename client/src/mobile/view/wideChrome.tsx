import type { ReactNode } from 'react';
import { StyleSheet, View } from 'react-native';

import { useNavigator } from '@shared/navigation';
import { SidebarPlaylists } from '@features/library';
import { PlayerBar } from '@features/playback';
import { Sidebar } from '@shared/ui';
import type { TabRoute } from '@shared/ui';

export interface WideChromeProps {
  activeRoute: string;
  onNavigate: (route: TabRoute) => void;
  children: ReactNode;
}

function WideChromeRow({ activeRoute, onNavigate, children }: WideChromeProps) {
  const navigator = useNavigator();
  return (
    <View style={styles.row}>
      <Sidebar
        activeRoute={activeRoute}
        onNavigate={onNavigate}
        playlists={<SidebarPlaylists navigator={navigator} />}
      />
      <View style={styles.content}>{children}</View>
    </View>
  );
}

export function WideChrome(props: WideChromeProps) {
  return (
    <View style={styles.root}>
      <WideChromeRow {...props} />
      <PlayerBar />
    </View>
  );
}

const styles = StyleSheet.create({
  root: { flex: 1, flexDirection: 'column' },
  row: { flex: 1, flexDirection: 'row' },
  content: { flex: 1 },
});
