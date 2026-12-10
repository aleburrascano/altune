import { createContext, use, type ReactNode } from 'react';

import { AuthProvider, type AppAuth, type SessionExpiry } from '@shared/auth';
import { DeviceProvider, type Device } from '@shared/device';
import { AppStateProvider, type AppStateHub } from '@shared/lifecycle';
import { DetailHandoffsProvider } from '@shared/navigation';
import { TrackCacheProvider } from '@shared/events';
import { testTrackCache } from '@testing/test/trackCache';
import { testAppState } from '@testing/fakes/lifecycle/inMemoryAppStateSource';
import { SessionLifecycleProvider, type SessionLifecycle } from '@shared/session';
import { TelemetryProvider, type Telemetry } from '@shared/telemetry';
import { DialogsProvider, platformDialogs, type Dialogs } from '@shared/ui';
import { testAppAuth, testDetailHandoffs, testExpiry, testLifecycle } from '@testing/test/session';
import { testDevice } from '@testing/test/device';
import { testTelemetry } from '@testing/test/telemetry';

interface RootInstances {
  appState?: AppStateHub | undefined;
  telemetry?: Telemetry | undefined;
  dialogs?: Dialogs | undefined;
  device?: Device | undefined;
}

interface TestServicesProps extends RootInstances {
  lifecycle?: SessionLifecycle | undefined;
  auth?: AppAuth | undefined;
  expiry?: SessionExpiry | undefined;
  children?: ReactNode;
}

const OuterInstancesContext = createContext<RootInstances>({});

export function TestServices({
  lifecycle = testLifecycle,
  auth = testAppAuth,
  expiry = testExpiry,
  appState,
  telemetry,
  dialogs,
  device,
  children,
}: TestServicesProps) {
  const outer = use(OuterInstancesContext);
  const chosen: RootInstances = {
    appState: appState ?? outer.appState,
    telemetry: telemetry ?? outer.telemetry,
    dialogs: dialogs ?? outer.dialogs,
    device: device ?? outer.device,
  };
  return (
    <OuterInstancesContext.Provider value={chosen}>
      <SessionLifecycleProvider lifecycle={lifecycle}>
        <AppStateProvider hub={chosen.appState ?? testAppState}>
          <DetailHandoffsProvider handoffs={testDetailHandoffs}>
            <TrackCacheProvider trackCache={testTrackCache}>
              <DeviceProvider device={chosen.device ?? testDevice}>
                <TelemetryProvider telemetry={chosen.telemetry ?? testTelemetry}>
                  <DialogsProvider dialogs={chosen.dialogs ?? platformDialogs}>
                    <AuthProvider source={auth.source} expiry={expiry}>
                      {children}
                    </AuthProvider>
                  </DialogsProvider>
                </TelemetryProvider>
              </DeviceProvider>
            </TrackCacheProvider>
          </DetailHandoffsProvider>
        </AppStateProvider>
      </SessionLifecycleProvider>
    </OuterInstancesContext.Provider>
  );
}
