import type { BottomTabBarProps } from 'expo-router/js-tabs';
import { Tabs } from 'expo-router/js-tabs';
import { usePathname } from 'expo-router';
import { useState } from 'react';
import { View } from 'react-native';

import { useActiveDownloadItems, DownloadsBar, DownloadsSheet } from '@features/download';
import { MiniPlayer } from '@features/playback';
import { useWideWebLayout, TabBar } from '@shared/ui';
import { TabsTitle } from '@/mobile';

function ActivityDock() {
  const downloads = useActiveDownloadItems();
  const [sheetOpen, setSheetOpen] = useState(false);

  return (
    <View>
      {downloads.length > 0 ? (
        <DownloadsBar items={downloads} onPress={() => setSheetOpen(true)} />
      ) : null}
      <MiniPlayer />
      <DownloadsSheet
        visible={sheetOpen && downloads.length > 0}
        items={downloads}
        onClose={() => setSheetOpen(false)}
      />
    </View>
  );
}

function renderWideTabBar() {
  return <ActivityDock />;
}

function renderNarrowTabBar(props: BottomTabBarProps) {
  return (
    <>
      <ActivityDock />
      <TabBar {...props} />
    </>
  );
}

interface TabsContentProps {
  readonly isWide: boolean;
}

function TabsContent({ isWide }: TabsContentProps) {
  return (
    <Tabs
      screenOptions={{ headerShown: false }}
      tabBar={isWide ? renderWideTabBar : renderNarrowTabBar}
    >
      <Tabs.Screen name="discover" options={{ title: 'Discover' }} />
      <Tabs.Screen name="library" options={{ title: 'Library' }} />
      <Tabs.Screen name="settings" options={{ title: 'Settings' }} />
    </Tabs>
  );
}

export default function TabsLayout() {
  const isWide = useWideWebLayout();
  const pathname = usePathname();

  return (
    <View style={styles.container}>
      <TabsTitle pathname={pathname} />
      <TabsContent isWide={isWide} />
    </View>
  );
}

const styles = { container: { flex: 1, flexDirection: 'column' as const } };
