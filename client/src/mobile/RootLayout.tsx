import '@/mobile/installDeviceFileStore';
import { Inter_400Regular, Inter_500Medium, Inter_600SemiBold } from '@expo-google-fonts/inter';
import {
  PlusJakartaSans_600SemiBold,
  PlusJakartaSans_700Bold,
} from '@expo-google-fonts/plus-jakarta-sans';
import { QueryClientProvider } from '@tanstack/react-query';
import { Asset } from 'expo-asset';
import { useFonts } from 'expo-font';
import { Stack } from 'expo-router';
import * as SplashScreen from 'expo-splash-screen';
import { StatusBar } from 'expo-status-bar';
import { useEffect, useState, type ReactNode } from 'react';
import { Platform } from 'react-native';
import { GestureHandlerRootView } from 'react-native-gesture-handler';
import { SafeAreaProvider } from 'react-native-safe-area-context';

import { installApiBase } from '@shared/apiConfig';
import { authIntentClient, installAuthClient } from '@shared/auth';
import { onIdentityChange, onSignOut } from '@shared/session';
import { installBuild } from '@shared/device';
import { warn } from '@shared/log';
import { createQueryClient } from '@shared/query';
import { appAuthParts, createAuthClient } from '@/mobile/authClient';
import { StagingBanner } from '@/mobile/frame/StagingBanner';
import { useNavigator } from '@shared/navigation';
import {
  AuthGate,
  createAttemptLockoutStore,
  createAuthIntents,
  createRecoveryUnlockStore,
  createSignInHealth,
  SignInProvider,
  httpAuthPort,
  nativeAuthBrowser,
  nativeLinkEvents,
  startAppAuthDeepLinks,
} from '@features/signIn';
import { createSearchStateStore } from '@features/discovery';
import {
  createAppTelemetry,
  followSignedInUser,
  installGlobalErrorReporting,
  installTelemetry,
} from '@shared/telemetry';
import {
  createPlayerStores,
  usePlayback,
  installArtworkPlaceholder,
  PlaybackProvider,
  SleepTimerBridge,
  startPlaybackService,
} from '@features/player';
import { createAcquisition } from '@features/acquisition';
import { createQueueStore } from '@features/queue';
import { systemRandom } from '@shared/id';
import {
  OfflineReconcileBridge,
  createOffline,
  httpOfflinePort,
  useOffline,
} from '@features/offline';
import {
  useWideWebLayout,
  ScreenBoundary,
  TapFeedbackProvider,
  ThemeProvider,
  tapFeedback,
  themes,
  useThemePreference,
} from '@shared/ui';
import { AppChrome } from '@/mobile/frame/AppChrome';
import { FeaturePorts } from '@/mobile/wiring/FeaturePorts';
import { featurePlayers } from '@/mobile/wiring/featurePlayers';
import { featureQueues } from '@/mobile/wiring/featureQueues';
import { PlayerNavigationBridge } from '@/mobile/wiring/PlayerNavigationBridge';
import { playerAudioReplacements } from '@/mobile/wiring/bridges/playerToAcquisition';
import { playerPinnedAudio } from '@/mobile/wiring/bridges/playerToOffline';
import { playerQueue } from '@/mobile/wiring/bridges/playerToQueue';
import { httpFeaturePorts } from '@/mobile/wiring/httpFeaturePorts';
import { PlaybackShortcuts, SystemNavigationBar } from '@/mobile/frame/platformExtras';
import { reportOtaLaunchFailures } from '@/mobile/otaLaunchReport';
import { ScreenViewsBridge, ServerEventsBridge } from '@/mobile/serverEvents';
import { chainUncaughtErrorHandler, runtimeErrorHandlers } from '@/mobile/uncaughtErrors';
import {
  chainWindowUncaughtErrors,
  chainWindowUnhandledRejections,
  runtimeWindow,
} from '@/mobile/webErrorListeners';

installApiBase(process.env.EXPO_PUBLIC_API_URL, __DEV__);
installBuild({ platform: Platform.OS, commit: process.env.EXPO_PUBLIC_BUILD_COMMIT });
installAuthClient(
  createAuthClient(
    {
      url: process.env.EXPO_PUBLIC_SUPABASE_URL,
      anonKey: process.env.EXPO_PUBLIC_SUPABASE_ANON_KEY,
    },
    appAuthParts(),
  ),
);

const acquisition = createAcquisition({ onSignOut });
const offline = createOffline({
  port: httpOfflinePort,
  now: () => performance.now(),
  random: () => Math.random(),
  onSignOut,
  onIdentityChange,
});
const attemptLockout = createAttemptLockoutStore();
const recoveryUnlock = createRecoveryUnlockStore(onSignOut);
const searchState = createSearchStateStore(onSignOut);
const playerStores = createPlayerStores();
const queueStore = createQueueStore({ random: systemRandom });
const queueForPlayer = playerQueue(queueStore);
const signInHealth = createSignInHealth();
const authIntents = createAuthIntents({
  recovery: recoveryUnlock,
  health: signInHealth,
  authClient: authIntentClient,
});

function artworkPlaceholderUri(): string {
  const asset = Asset.fromModule(require('@assets/artwork-placeholder.png'));
  return asset.localUri ?? asset.uri;
}

installArtworkPlaceholder(artworkPlaceholderUri);
startPlaybackService(
  playerStores,
  playerPinnedAudio(offline),
  playerAudioReplacements(acquisition),
  queueForPlayer.store,
);

void SplashScreen.preventAutoHideAsync();

installTelemetry(createAppTelemetry());
followSignedInUser();
const globalWindow = runtimeWindow();
const chainRuntimeErrors = chainUncaughtErrorHandler(runtimeErrorHandlers());
const chainWindowErrors = chainWindowUncaughtErrors(globalWindow);
installGlobalErrorReporting((onError) => {
  chainRuntimeErrors(onError);
  chainWindowErrors(onError);
}, chainWindowUnhandledRejections(globalWindow));
reportOtaLaunchFailures().catch((error: unknown) => {
  warn('[telemetry] reading update logs failed', error);
});

function ConnectedOfflineReconcile() {
  const { usePinnedStore } = useOffline();
  const reconcile = usePinnedStore((state) => state.reconcile);
  return <OfflineReconcileBridge reconcile={reconcile} />;
}

function AuthDeepLinkBridge() {
  const router = useNavigator();

  useEffect(() => startAppAuthDeepLinks(nativeLinkEvents, router, authIntents), [router]);
  return null;
}

function playerScreenOptions(isWideWeb: boolean) {
  return isWideWeb
    ? { animation: 'none' as const }
    : {
        presentation: 'fullScreenModal' as const,
        animation: 'slide_from_bottom' as const,
        gestureEnabled: true,
      };
}

interface PlayerProvidersProps {
  children: ReactNode;
}

function PlayerProviders({ children }: PlayerProvidersProps) {
  return (
    <PlayerNavigationBridge stores={playerStores} queue={queueForPlayer}>
      <PlaybackProvider>{children}</PlaybackProvider>
    </PlayerNavigationBridge>
  );
}

export default function RootLayout() {
  const isWideWeb = useWideWebLayout();
  const [queryClient] = useState(createQueryClient);

  const scheme = useThemePreference((s) => s.scheme);
  const activeTheme = themes[scheme];

  const [fontsLoaded, fontError] = useFonts({
    PlusJakartaSans_600SemiBold,
    PlusJakartaSans_700Bold,
    Inter_400Regular,
    Inter_500Medium,
    Inter_600SemiBold,
  });

  useEffect(() => {
    if (fontsLoaded || fontError) {
      void SplashScreen.hideAsync();
    }
  }, [fontsLoaded, fontError]);

  if (!fontsLoaded && !fontError) {
    return null;
  }

  return (
    <GestureHandlerRootView style={{ flex: 1 }}>
      <QueryClientProvider client={queryClient}>
        <SignInProvider
          port={httpAuthPort}
          browser={nativeAuthBrowser}
          lockout={attemptLockout}
          recovery={recoveryUnlock}
          intents={authIntents}
          health={signInHealth}
        >
          <FeaturePorts
            ports={httpFeaturePorts}
            searchState={searchState}
            offline={offline}
            acquisition={acquisition}
            players={featurePlayers}
            queues={featureQueues}
            queueStore={queueStore}
          >
            <TapFeedbackProvider feedback={tapFeedback}>
              <ThemeProvider>
                <SafeAreaProvider>
                  <StatusBar style={scheme === 'dark' ? 'light' : 'dark'} />
                  <SystemNavigationBar scheme={scheme} />
                  <AuthDeepLinkBridge />
                  <StagingBanner supabaseUrl={process.env.EXPO_PUBLIC_SUPABASE_URL} />
                  <AuthGate>
                    <ServerEventsBridge />
                    <ScreenViewsBridge />
                    <PlayerProviders>
                      <SleepTimerBridge />
                      <ConnectedOfflineReconcile />
                      <PlaybackShortcuts usePlayback={usePlayback} />
                      <ScreenBoundary>
                        <AppChrome isWideWeb={isWideWeb}>
                          <Stack
                            screenOptions={{
                              headerShown: false,
                              contentStyle: { backgroundColor: activeTheme.color.canvas },
                            }}
                          >
                            <Stack.Screen name="(tabs)" />
                            <Stack.Screen name="(auth)" />
                            <Stack.Screen name="reset-password" />
                            <Stack.Screen name="player" options={playerScreenOptions(isWideWeb)} />
                          </Stack>
                        </AppChrome>
                      </ScreenBoundary>
                    </PlayerProviders>
                  </AuthGate>
                </SafeAreaProvider>
              </ThemeProvider>
            </TapFeedbackProvider>
          </FeaturePorts>
        </SignInProvider>
      </QueryClientProvider>
    </GestureHandlerRootView>
  );
}
