import { createAppAccountFlows, createSessionTelemetry } from '@features/account';
import { bindListenSignals, createHttpLyricsPort } from '@features/playback';
import type { AuthClientParts } from '@shared/auth';
import { appAuthParts, createAuthClient } from '@shared/auth';
import { createDevicePrefs, createLocalPrefsStorage, createThemeRoot } from '@shared/devicePrefs';
import type { Telemetry } from '@shared/telemetry';
import {
  browserInteractionHost,
  installWindowErrorReporting,
  watchInteractions,
} from '@shared/telemetry';
import { MutationCache, QueryCache, QueryClient } from '@tanstack/react-query';
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { App } from '@/web/view/App';
import { createAppLifecycle, localDay } from '@/web/wiring/appLifecycle';
import { createClient, createClientTelemetry } from '@/web/wiring/client';
import { createAppDownloads } from '@/web/wiring/downloadPorts';
import { createLibraryPorts } from '@/web/wiring/libraryPorts';
import { createAppPlayer } from '@/web/wiring/playerParts';
import { createSearchPorts } from '@/web/wiring/searchPorts';
import { createSettingsPorts } from '@/web/wiring/settingsPorts';

export function mount(
  container: HTMLElement,
  origin: string,
  parts: AuthClientParts = appAuthParts(),
): void {
  const sessionTelemetry = createSessionTelemetry();
  const source = createAuthClient({ origin }, { ...parts, observer: sessionTelemetry.observer });
  const base = createClientTelemetry(origin, source, parts.fetch, window);
  const lifecycle = createAppLifecycle({
    telemetry: base,
    document,
    storage: createLocalPrefsStorage(),
    frames: (run) => {
      requestAnimationFrame(() => {
        run();
      });
    },
    online: () => navigator.onLine,
    today: localDay,
    path: () => window.location.pathname,
    interactions: watchInteractions(browserInteractionHost()).worst,
  });
  const telemetry: Telemetry = {
    ...base,
    reportClientError: (error, errorSource) => {
      lifecycle.crashed(errorSource);
      base.reportClientError(error, errorSource);
    },
  };
  sessionTelemetry.bind(telemetry);
  installWindowErrorReporting(window, telemetry.reportClientError);
  const queries = new QueryClient({
    queryCache: new QueryCache({
      onError: (error) => {
        telemetry.reportClientError(error, 'query');
      },
    }),
    mutationCache: new MutationCache({
      onError: (error) => {
        telemetry.reportClientError(error, 'mutation');
      },
    }),
  });
  const client = createClient(origin, source, parts.fetch);
  const player = createAppPlayer(
    {
      origin,
      scope: window,
      journeys: {
        env: telemetry.journeyEnv,
        record: (event) => {
          telemetry.record(event);
        },
        opened: () => sessionTelemetry.forkOpened(),
      },
    },
    client,
    source,
    parts.fetch,
  );
  bindListenSignals(player, telemetry);
  source.onAuthStateChange((event, session) => {
    if (event === 'SIGNED_OUT') {
      lifecycle.signedOut();
      telemetry.signOut();
      telemetry.setOwner(null);
      queries.clear();
      player.reset();
    } else if (session !== null) {
      telemetry.setOwner(session.user.id);
      lifecycle.signedIn();
      if (event !== 'TOKEN_REFRESHED') player.start();
    }
  });
  createRoot(container).render(
    <StrictMode>
      <App
        telemetry={telemetry}
        source={source}
        account={createAppAccountFlows({ source, telemetry })}
        queries={queries}
        player={player}
        lyrics={createHttpLyricsPort(client)}
        downloads={createAppDownloads({
          origin,
          client,
          source,
          fetch: parts.fetch,
          queries,
          telemetry,
        })}
        searchPorts={createSearchPorts(client, player)}
        libraryPorts={createLibraryPorts(client, player)}
        settingsPorts={createSettingsPorts(client, queries)}
        launch={lifecycle}
        prefs={createDevicePrefs({
          storage: createLocalPrefsStorage(),
          theme: createThemeRoot(document.documentElement),
        })}
      />
    </StrictMode>,
  );
}
