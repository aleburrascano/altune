function onPlatform<T>(os: string, load: () => T): T {
  const loaded: T[] = [];
  jest.isolateModules(() => {
    require('react-native').Platform.OS = os;
    loaded.push(load());
  });
  return loaded[0]!;
}

function selectedProviderName(
  os: string,
  module = '@features/player/view/PlaybackProvider',
): string {
  return onPlatform(os, () => {
    const { PlaybackProvider } = require(module);
    return PlaybackProvider.name;
  });
}

afterEach(() => {
  delete require('expo-constants').default.executionEnvironment;
});

describe('mh10: the playback provider and session store each platform selects', () => {
  it.each(['ios', 'android'])('selects the track-player provider on %s', (os) => {
    expect(selectedProviderName(os)).toBe('TrackPlayerPlaybackProvider');
  });

  it('selects the web audio provider on web', () => {
    expect(selectedProviderName('web', '@features/player/view/PlaybackProvider.web')).toBe(
      'WebPlaybackProvider',
    );
  });

  it.each(['ios', 'android'])('persists the native session in secure-store on %s', async (os) => {
    const { storage, secureStore } = onPlatform(os, () => ({
      storage: require('@shared/auth').appAuthParts().storage,
      secureStore: require('expo-secure-store').__secureStore,
    }));

    await storage.setItem('sb-session', 'serialized-session');

    expect(secureStore.read('sb-session')).toBe('serialized-session');
  });

  it.each(['ios', 'android'])('keeps the no-op provider in Expo Go on %s', (os) => {
    const selected = onPlatform(os, () => {
      const Constants = require('expo-constants').default;
      Object.defineProperty(Constants, 'executionEnvironment', {
        value: 'storeClient',
        configurable: true,
      });
      return require('@features/player/view/PlaybackProvider').PlaybackProvider.name;
    });

    expect(selected).toBe('ExpoGoPlaybackProvider');
  });
});
