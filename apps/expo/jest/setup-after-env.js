function restoreRealTimersBeforeRntlCleanup() {
  jest.useRealTimers();
}

if (typeof document !== 'undefined') {
  afterEach(restoreRealTimersBeforeRntlCleanup);
}

const { Platform } = require('react-native');

const platformTheProjectRunsOn = Platform.OS;

function restorePlatformOS() {
  Platform.OS = platformTheProjectRunsOn;
}

afterEach(restorePlatformOS);

const { configure } = require('@testing-library/react-native');

configure({ asyncUtilTimeout: 5000 });

const { fakeFetch, __http } = require('./doubles/fetch.js');

global.fetch = fakeFetch;

if (typeof window !== 'undefined' && typeof window.matchMedia !== 'function') {
  window.matchMedia = (query) => ({
    matches: false,
    media: query,
    onchange: null,
    addListener: () => {},
    removeListener: () => {},
    addEventListener: () => {},
    removeEventListener: () => {},
    dispatchEvent: () => false,
  });
}

require('./test/services');

function resetLogger() {
  require('./fakes/log/inMemoryLogger').restoreConsole();
}

function resetAppStateSource() {
  require('./test/services').resetTestAppState();
}

function fireFakeTimersBeforeStopping() {
  if ('clock' in setTimeout) jest.runOnlyPendingTimers();
}

async function stopTelemetryWork() {
  fireFakeTimersBeforeStopping();
  __http.abortHanging();
  await require('./test/services').stopTestTelemetry();
}

afterEach(stopTelemetryWork);

afterAll(stopTelemetryWork);

beforeEach(() => {
  resetLogger();
  require('./test/services').restoreTestSessionLookup();
  resetAppStateSource();
  require('expo-file-system').__fs.reset();
  require('expo-secure-store').__secureStore.reset();
  require('expo-crypto').__crypto.reset();
  require('react-native-track-player').__player.reset();
  __http.reset();
  require('./test/services').resetTestTelemetry();
});
