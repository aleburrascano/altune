import globals from 'globals';

const ANYWHERE = ['src/**/*'];
const SCREENS = ['src/features/*/view/**/*', 'src/shared/*/view/**/*', 'src/web/view/**/*'];
const COMPOSITION_ROOT = ['src/web/wiring/*', 'src/main.tsx'];

const AUTH_STORAGE = 'src/shared/auth/adapters/storage/authStorage.ts';
const PREFS_STORAGE = 'src/shared/devicePrefs/adapters/storage/localPrefsStorage.ts';
const AUTH_HTTP = 'src/shared/auth/adapters/http/client.ts';
const PKCE = 'src/shared/auth/adapters/crypto/pkce.ts';
const PLAYER_PARTS = 'src/web/wiring/playerParts.ts';
const LOG = 'src/shared/log/shell/log.ts';

const TIMERS = [
  'src/features/account/view/useRecoveryOpen.ts',
  'src/features/download/adapters/browser/scheduler.ts',
  'src/features/playback/adapters/browser/timers.ts',
  'src/features/playback/shell/playStartTracker.ts',
  'src/features/playback/shell/queueSaver.ts',
  'src/features/playback/shell/urlBook.ts',
  'src/shared/auth/adapters/http/api/session.ts',
  'src/shared/telemetry/adapters/browser/pageLifecycle.ts',
  'src/shared/timing/core/deadline.ts',
  'src/shared/timing/core/settleWithin.ts',
  'src/shared/ui/view/useDebouncedValue.ts',
];

export const EFFECT_HOMES = {
  clock: ['src/shared/timing/core/wallClock.ts'],
  http: [AUTH_HTTP],
  console: [LOG],
  webStorage: [AUTH_STORAGE, PREFS_STORAGE],
  credentials: [
    'src/shared/apiClient/adapters/http/apiClient.ts',
    'src/shared/auth/adapters/http/api/wire.ts',
  ],
};

export const CAPABILITY_HOMES = {
  language: Object.keys(globals.es2021),
  globals: {
    AbortController: ANYWHERE,
    HTMLElement: ANYWHERE,
    HTMLInputElement: ANYWHERE,
    Headers: ANYWHERE,
    Node: ANYWHERE,
    Response: ANYWHERE,
    TextDecoder: ANYWHERE,
    TextEncoder: ANYWHERE,
    URL: ANYWHERE,
    URLSearchParams: ANYWHERE,
    Audio: [PLAYER_PARTS],
    IntersectionObserver: ['src/features/search/view/useImpressions.ts'],
    MediaMetadata: [PLAYER_PARTS],
    PerformanceObserver: ['src/shared/telemetry/adapters/browser/interactions.ts'],
    addEventListener: SCREENS,
    btoa: [PKCE],
    caches: [PLAYER_PARTS],
    clearTimeout: TIMERS,
    console: EFFECT_HOMES.console,
    crypto: [
      PKCE,
      PLAYER_PARTS,
      'src/features/search/view/useWrongAlbum.ts',
      'src/web/wiring/client.ts',
      'src/web/wiring/libraryPorts.ts',
    ],
    document: COMPOSITION_ROOT,
    'document.activeElement': SCREENS,
    'document.addEventListener': [...SCREENS, PLAYER_PARTS],
    'document.body': SCREENS,
    'document.createElement': ['src/features/playback/adapters/browser/connectionWarmer.ts'],
    'document.documentElement': COMPOSITION_ROOT,
    'document.getElementById': COMPOSITION_ROOT,
    'document.head': [PLAYER_PARTS],
    'document.querySelector': ['src/features/playback/view/useShortcuts.ts'],
    'document.removeEventListener': SCREENS,
    'document.title': SCREENS,
    'document.visibilityState': [PLAYER_PARTS],
    fetch: EFFECT_HOMES.http,
    history: ['src/features/account/view/auth/LinkScreen.tsx'],
    innerHeight: SCREENS,
    innerWidth: SCREENS,
    localStorage: EFFECT_HOMES.webStorage,
    location: [
      ...COMPOSITION_ROOT,
      AUTH_HTTP,
      'src/features/account/view/auth/LinkScreen.tsx',
      'src/web/view/AppFrame.tsx',
    ],
    matchMedia: ['src/features/playback/view/PanelProvider.tsx'],
    navigator: [PLAYER_PARTS],
    'navigator.mediaSession': [PLAYER_PARTS],
    'navigator.onLine': COMPOSITION_ROOT,
    'navigator.storage': [PLAYER_PARTS],
    performance: ['src/shared/timing/core/monotonicClock.ts'],
    removeEventListener: SCREENS,
    requestAnimationFrame: ['src/web/view/useNavTaps.ts', 'src/web/wiring/mount.tsx'],
    setTimeout: TIMERS,
    window: COMPOSITION_ROOT,
  },
  packages: {
    '@tanstack/react-query': ANYWHERE,
    react: [...SCREENS, 'src/shared/*/index.ts', ...COMPOSITION_ROOT],
    'react-dom': ['src/shared/ui/view/Menu.tsx', 'src/web/wiring/mount.tsx'],
    'react-router-dom': [...SCREENS, ...COMPOSITION_ROOT],
  },
};
