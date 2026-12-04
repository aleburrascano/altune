import {
  type AppRuntime,
  type Build,
  type UpdatesState,
  createDevice,
  isPrerender,
  isWebPlatform,
  webOrigin,
} from '@shared/device';

const RUNNING_UPDATE_ID = '1a2b3c4d-5e6f-4a1b-8c2d-3e4f5a6b7c8d';
const BUILD_COMMIT = '0123456789abcdef0123';

const UPDATES_OFF: UpdatesState = { isEnabled: false, isEmbeddedLaunch: true, updateId: null };

const RUNNING_AN_UPDATE: UpdatesState = {
  isEnabled: true,
  isEmbeddedLaunch: false,
  updateId: RUNNING_UPDATE_ID,
};

function runtimeWith(facts: Partial<AppRuntime>): AppRuntime {
  return {
    manifestVersion: () => undefined,
    declaredScheme: () => undefined,
    executionEnvironment: () => 'bare',
    updates: () => UPDATES_OFF,
    ...facts,
  };
}

function deviceWith(facts: Partial<AppRuntime>, build: Partial<Build> = {}) {
  return createDevice({
    runtime: runtimeWith(facts),
    build: { platform: 'ios', commit: undefined, ...build },
  });
}

afterEach(() => {
  Reflect.deleteProperty(globalThis, 'window');
});

describe('appVersion', () => {
  it('returns the manifest version', () => {
    expect(deviceWith({ manifestVersion: () => '1.2.3' }).appVersion()).toBe('1.2.3');
  });

  it('returns dev when the manifest has no version', () => {
    expect(deviceWith({}).appVersion()).toBe('dev');
  });
});

describe('appVersionLabel', () => {
  it('names the over-the-air update the app is running', () => {
    const device = deviceWith({ manifestVersion: () => '2.1.1', updates: () => RUNNING_AN_UPDATE });
    expect(device.appVersionLabel()).toBe('2.1.1 · update 1a2b3c4d');
  });

  it('is the bare version when the app runs the update built into the install', () => {
    const device = deviceWith({
      manifestVersion: () => '2.1.1',
      updates: () => ({ ...RUNNING_AN_UPDATE, isEmbeddedLaunch: true }),
    });
    expect(device.appVersionLabel()).toBe('2.1.1');
  });

  it('is the bare version when updates are off', () => {
    const device = deviceWith({
      manifestVersion: () => '2.1.1',
      updates: () => ({ ...RUNNING_AN_UPDATE, isEnabled: false }),
    });
    expect(device.appVersionLabel()).toBe('2.1.1');
  });
});

describe('telemetryVersion', () => {
  it('joins the short build commit to the version label', () => {
    const device = deviceWith(
      { manifestVersion: () => '2.1.1', updates: () => RUNNING_AN_UPDATE },
      { platform: 'android', commit: BUILD_COMMIT },
    );
    expect(device.telemetryVersion()).toBe('0123456789ab/2.1.1 · update 1a2b3c4d');
  });

  it.each([[undefined], ['']])('says dev when the build has commit %p', (commit) => {
    const device = deviceWith({ manifestVersion: () => '2.1.1' }, { platform: 'android', commit });
    expect(device.telemetryVersion()).toBe('dev/2.1.1');
  });
});

describe('platformName', () => {
  it('is the platform the build was made with', () => {
    expect(deviceWith({}, { platform: 'android' }).platformName()).toBe('android');
  });
});

describe('declaredAppScheme', () => {
  it('returns the raw scheme value', () => {
    const device = deviceWith({ declaredScheme: () => ['altune', 'altune-dev'] });
    expect(device.declaredAppScheme()).toEqual(['altune', 'altune-dev']);
  });

  it('returns undefined when no scheme is declared', () => {
    expect(deviceWith({}).declaredAppScheme()).toBeUndefined();
  });
});

describe('isExpoGoRuntime', () => {
  it('is true in the store client', () => {
    expect(deviceWith({ executionEnvironment: () => 'storeClient' }).isExpoGoRuntime()).toBe(true);
  });

  it.each(['standalone', 'bare'])('is false in %s', (environment) => {
    expect(deviceWith({ executionEnvironment: () => environment }).isExpoGoRuntime()).toBe(false);
  });
});

describe('two devices', () => {
  it('keep their own facts, with no state shared between them', () => {
    const first = deviceWith({ manifestVersion: () => '1.0.0' });
    const second = deviceWith({ manifestVersion: () => '2.0.0' });
    expect([first.appVersion(), second.appVersion()]).toEqual(['1.0.0', '2.0.0']);
  });
});

describe('webOrigin', () => {
  it('returns null on native even when a window origin exists', () => {
    Object.defineProperty(globalThis, 'window', {
      value: { location: { origin: 'https://altune.example' } },
      configurable: true,
    });
    expect(webOrigin()).toBeNull();
  });
});

describe('isPrerender', () => {
  it('is false on native, where there is no window either', () => {
    expect(isPrerender()).toBe(false);
  });
});

describe('isWebPlatform', () => {
  it('returns false on native', () => {
    expect(isWebPlatform()).toBe(false);
  });
});
