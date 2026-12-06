import { Stack } from 'expo-router';

import { useWideWebLayout, ScreenBoundary } from '@shared/ui';

const WIDE_MODAL_OPTIONS = {};

const NARROW_MODAL_OPTIONS = {
  presentation: 'modal' as const,
  animation: 'slide_from_bottom' as const,
  gestureEnabled: true,
};

export default function PlayerLayout() {
  const isWideWeb = useWideWebLayout();
  const modalOptions = isWideWeb ? WIDE_MODAL_OPTIONS : NARROW_MODAL_OPTIONS;

  return (
    <ScreenBoundary>
      <Stack screenOptions={{ headerShown: false }}>
        <Stack.Screen name="index" />
        <Stack.Screen name="queue" options={modalOptions} />
        <Stack.Screen name="lyrics" options={modalOptions} />
      </Stack>
    </ScreenBoundary>
  );
}
