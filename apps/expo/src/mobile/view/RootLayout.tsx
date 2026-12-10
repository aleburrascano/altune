import { deviceFileStore } from '@shared/files';
import { Inter_400Regular, Inter_500Medium, Inter_600SemiBold } from '@expo-google-fonts/inter';
import {
  PlusJakartaSans_600SemiBold,
  PlusJakartaSans_700Bold,
} from '@expo-google-fonts/plus-jakarta-sans';
import { QueryClientProvider } from '@tanstack/react-query';
import { Asset } from 'expo-asset';
import { useFonts } from 'expo-font';
import {
  DarkTheme,
  DefaultTheme,
  Stack,
  ThemeProvider as NavigationThemeProvider,
} from 'expo-router';
import * as SplashScreen from 'expo-splash-screen';
import { StatusBar } from 'expo-status-bar';
import { useEffect, useState, type ReactNode } from 'react';
import { Platform } from 'react-native';
import { GestureHandlerRootView } from 'react-native-gesture-handler';
import { SafeAreaProvider } from 'react-native-safe-area-context';
import { useStore } from 'zustand';

import { createEnvDevice } from '@/mobile/wiring/appDevice';
import { AuthDeepLinkBridge } from '@/mobile/wiring/AuthDeepLinkBridge';
import { publicEnv } from '@/mobile/wiring/publicEnv';
import { AuthProvider, createSessionExpiry } from '@shared/auth';
import { createSessionLifecycle, SessionLifecycleProvider } from '@shared/session';
import { DeviceProvider, isPrerender, isWebPlatform, webOrigin } from '@shared/device';
import type { AppSurface } from '@shared/apiConfig';
import { warn } from '@shared/log';
import { createQueryClient } from '@shared/query';
import { StagingBanner } from '@/mobile/view/StagingBanner';
import { createDetailHandoffs, DetailHandoffsProvider } from '@shared/navigation';
import { AppStateProvider, createAppStateHub, nativeAppStateSource } from '@shared/lifecycle';
import { createTrackCache, TrackCacheProvider } from '@shared/events';
import {
  AuthGate,
  createAttemptLockoutStore,
  createAuthIntents,
  createRecoveryUnlockStore,
  createSignInHealth,
  SignInProvider,
  createHttpAuthPort,
  nativeAuthBrowser,
  nativeLinkEvents,
} from '@features/account';
import { createSearchStateStore } from '@features/search';
import {
  createAppTelemetry,
  createOutboxStore,
  createTelemetrySender,
  installAppErrorReporting,
  launchFailureReporter,
  reportOtaLaunchFailures,
  TelemetryProvider,
} from '@shared/telemetry';
import {
  createNativeSession,
  createPlaybackHttp,
  createPlayerStores,
  selectPlaybackProvider,
  SleepTimerBridge,
  startPlaybackService,
  createQueueStore,
} from '@features/playback';
import { createAcquisition } from '@features/download';
import { systemRandom } from '@shared/id';
import { monotonicNow } from '@shared/timing';
import {
  OfflineReconcileBridge,
  createOffline,
  createHttpOfflinePort,
  useOffline,
} from '@features/offline';
import {
  ARTWORK_PLACEHOLDER,
  useWideWebLayout,
  ScreenBoundary,
  TapFeedbackProvider,
  ThemePreferenceProvider,
  ThemeProvider,
  createShowFailure,
  createThemePreference,
  DialogsProvider,
  platformDialogs,
  tapFeedback,
  themes,
  useThemePreference,
} from '@shared/ui';
import { AppChrome } from '@/mobile/view/AppChrome';
import { FeaturePorts } from '@/mobile/wiring/FeaturePorts';
import { PlaybackPorts } from '@/mobile/wiring/PlaybackPorts';
import { PlayerNavigationBridge } from '@/mobile/wiring/PlayerNavigationBridge';
import { playerAudioReplacements } from '@/mobile/bridges/playbackToDownload';
import { playerPinnedAudio } from '@/mobile/bridges/playbackToOffline';
import { playerQueue } from '@/mobile/bridges/queuePlayback';
import { createApis } from '@/mobile/wiring/apis';
import { createRootAuth } from '@/mobile/wiring/rootAuth';
import { createAppApiClient } from '@/mobile/wiring/appApiClient';
import { createHttpFeaturePorts } from '@/mobile/wiring/httpFeaturePorts';
import { PlaybackShortcuts, SystemNavigationBar } from '@/mobile/view/platformExtras';
import { ScreenViewsBridge, ServerEventsBridge } from '@/mobile/wiring/serverEvents';

function appSurface(): AppSurface {
  if (isPrerender()) return 'prerender';
  return isWebPlatform() ? 'web' : 'native';
}

const sessionLifecycle = createSessionLifecycle({ warn });
const { onIdentityChange, onSignOut } = sessionLifecycle;
const appState = createAppStateHub(nativeAppStateSource);
const detailHandoffs = createDetailHandoffs({ onSignOut });
const trackCache = createTrackCache();
const sessionExpiry = createSessionExpiry(sessionLifecycle);
const appAuth = createRootAuth({ url: publicEnv(process.env.EXPO_PUBLIC_AUTH_URL) });
const device = createEnvDevice(Platform.OS);
const apiClient = createAppApiClient(
  {
    apiUrl: publicEnv(process.env.EXPO_PUBLIC_API_URL),
    mode: __DEV__ ? 'dev' : 'release',
    surface: appSurface(),
    pageOrigin: webOrigin(),
  },
  { auth: appAuth.auth, expiry: sessionExpiry, device },
);
const telemetry = createAppTelemetry({
  store: createOutboxStore(deviceFileStore, { warn }),
  send: createTelemetrySender(apiClient),
  session: sessionLifecycle,
  appState,
  appVersion: device.appVersion,
});
const dialogs = platformDialogs;
const showFailure = createShowFailure({ telemetry, dialogs });
const apis = createApis(apiClient);
const featurePorts = createHttpFeaturePorts(apis, {
  telemetry,
  alerts: { showFailure, dialogs },
});
const authPort = createHttpAuthPort({ client: apiClient, appVersion: device.appVersion });
const PlaybackProvider = selectPlaybackProvider(device);

const acquisition = createAcquisition({ onSignOut, telemetry });
const offline = createOffline({
  port: createHttpOfflinePort(apis),
  now: monotonicNow,
  random: systemRandom,
  onSignOut,
  onIdentityChange,
  fileStore: deviceFileStore,
  telemetry,
});
const themePreference = createThemePreference({ files: deviceFileStore, log: { warn } });
const attemptLockout = createAttemptLockoutStore();
const recoveryUnlock = createRecoveryUnlockStore(onSignOut);
const searchState = createSearchStateStore(onSignOut);
const playerStores = createPlayerStores(telemetry);
const queueStore = createQueueStore({ random: systemRandom });
const queueForPlayer = playerQueue(queueStore);
const signInHealth = createSignInHealth(telemetry);
const authIntents = createAuthIntents({
  recovery: recoveryUnlock,
  health: signInHealth,
  authClient: () => appAuth.authIntentClient(),
});

function artworkPlaceholderUri(): string {
  if (typeof ARTWORK_PLACEHOLDER !== 'number') return ARTWORK_PLACEHOLDER.uri;
  const asset = Asset.fromModule(ARTWORK_PLACEHOLDER);
  return asset.localUri ?? asset.uri;
}

const playbackPort = createPlaybackHttp(playerPinnedAudio(offline), apis);
const nativeSession = createNativeSession({
  port: playbackPort,
  lifecycle: sessionLifecycle,
  telemetry,
  authSource: appAuth.source,
  stores: playerStores,
  artworkPlaceholderUri,
});
startPlaybackService(
  nativeSession,
  playerAudioReplacements(acquisition),
  queueForPlayer.store,
  device,
);

void SplashScreen.preventAutoHideAsync();

telemetry.followSignedInUser();
installAppErrorReporting(telemetry);
reportOtaLaunchFailures(launchFailureReporter(telemetry)).catch((error: unknown) => {
  warn('[telemetry] reading update logs failed', error);
});

function ConnectedOfflineReconcile() {
  const { pinnedStore } = useOffline();
  const reconcile = useStore(pinnedStore, (state) => state.reconcile);
  return <OfflineReconcileBridge reconcile={reconcile} />;
}

const WIDE_PLAYER_SCREEN_OPTIONS = { animation: 'none' as const };

const NARROW_PLAYER_SCREEN_OPTIONS = {
  presentation: 'fullScreenModal' as const,
  animation: 'slide_from_bottom' as const,
  gestureEnabled: true,
};

interface PlayerProvidersProps {
  children: ReactNode;
}

function PlayerProviders({ children }: PlayerProvidersProps) {
  return (
    <PlayerNavigationBridge
      port={playbackPort}
      session={nativeSession}
      stores={playerStores}
      queue={queueForPlayer}
    >
      <PlaybackProvider>
        <PlaybackPorts>{children}</PlaybackPorts>
      </PlaybackProvider>
    </PlayerNavigationBridge>
  );
}

export default function RootLayout() {
  return (
    <SessionLifecycleProvider lifecycle={sessionLifecycle}>
      <AppStateProvider hub={appState}>
        <DetailHandoffsProvider handoffs={detailHandoffs}>
          <TrackCacheProvider trackCache={trackCache}>
            <DeviceProvider device={device}>
              <TelemetryProvider telemetry={telemetry}>
                <DialogsProvider dialogs={dialogs}>
                  <AuthProvider source={appAuth.source} expiry={sessionExpiry}>
                    <ThemePreferenceProvider store={themePreference}>
                      <ThemedRoot />
                    </ThemePreferenceProvider>
                  </AuthProvider>
                </DialogsProvider>
              </TelemetryProvider>
            </DeviceProvider>
          </TrackCacheProvider>
        </DetailHandoffsProvider>
      </AppStateProvider>
    </SessionLifecycleProvider>
  );
}

const NAVIGATION_THEMES = {
  dark: { ...DarkTheme, colors: { ...DarkTheme.colors, background: themes.dark.color.canvas } },
  light: {
    ...DefaultTheme,
    colors: { ...DefaultTheme.colors, background: themes.light.color.canvas },
  },
};

function ThemedRoot() {
  const isWideWeb = useWideWebLayout();
  const [queryClient] = useState(() => createQueryClient({ random: systemRandom }, telemetry));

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
          auth={appAuth}
          port={authPort}
          browser={nativeAuthBrowser}
          lockout={attemptLockout}
          recovery={recoveryUnlock}
          intents={authIntents}
          health={signInHealth}
        >
          <FeaturePorts
            ports={featurePorts}
            searchState={searchState}
            offline={offline}
            acquisition={acquisition}
            queueStore={queueStore}
          >
            <TapFeedbackProvider feedback={tapFeedback}>
              <ThemeProvider>
                <NavigationThemeProvider value={NAVIGATION_THEMES[scheme]}>
                  <SafeAreaProvider>
                    <StatusBar style={scheme === 'dark' ? 'light' : 'dark'} />
                    <SystemNavigationBar scheme={scheme} />
                    <AuthDeepLinkBridge links={nativeLinkEvents} intents={authIntents} />
                    <StagingBanner authUrl={publicEnv(process.env.EXPO_PUBLIC_AUTH_URL)} />
                    <AuthGate>
                      <ServerEventsBridge api={apiClient} auth={appAuth.auth} />
                      <ScreenViewsBridge />
                      <PlayerProviders>
                        <SleepTimerBridge />
                        <ConnectedOfflineReconcile />
                        <PlaybackShortcuts />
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
                              <Stack.Screen
                                name="player"
                                options={
                                  isWideWeb
                                    ? WIDE_PLAYER_SCREEN_OPTIONS
                                    : NARROW_PLAYER_SCREEN_OPTIONS
                                }
                              />
                            </Stack>
                          </AppChrome>
                        </ScreenBoundary>
                      </PlayerProviders>
                    </AuthGate>
                  </SafeAreaProvider>
                </NavigationThemeProvider>
              </ThemeProvider>
            </TapFeedbackProvider>
          </FeaturePorts>
        </SignInProvider>
      </QueryClientProvider>
    </GestureHandlerRootView>
  );
}
