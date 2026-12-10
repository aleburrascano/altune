import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { QueryClient } from '@tanstack/react-query';
import { appAuthParts, createAuthClient } from '@shared/auth';
import type { AuthClientParts } from '@shared/auth';
import { createDevicePrefs, createLocalPrefsStorage, createThemeRoot } from '@shared/devicePrefs';
import { createHttpLyricsPort } from '@features/playback';
import { createSettingsPorts } from '@/web/wiring/settingsPorts';
import { createAppDownloads } from '@/web/wiring/downloadPorts';
import { createLibraryPorts } from '@/web/wiring/libraryPorts';
import { createClient } from '@/web/wiring/client';
import { createAppPlayer } from '@/web/wiring/playerParts';
import { createSearchPorts } from '@/web/wiring/searchPorts';
import { App } from '@/web/view/App';

export function mount(
  container: HTMLElement,
  origin: string,
  parts: AuthClientParts = appAuthParts(),
): void {
  const source = createAuthClient({ origin }, parts);
  const queries = new QueryClient();
  const client = createClient(origin, source, parts.fetch);
  const player = createAppPlayer(origin, client, source, parts.fetch, window);
  source.onAuthStateChange((event, session) => {
    if (event === 'SIGNED_OUT') {
      queries.clear();
      player.reset();
    } else if (event !== 'TOKEN_REFRESHED' && session !== null) {
      player.start();
    }
  });
  createRoot(container).render(
    <StrictMode>
      <App
        source={source}
        queries={queries}
        player={player}
        lyrics={createHttpLyricsPort(client)}
        downloads={createAppDownloads(origin, client, source, parts.fetch, queries)}
        searchPorts={createSearchPorts(client, player)}
        libraryPorts={createLibraryPorts(client, player)}
        settingsPorts={createSettingsPorts(client, queries)}
        prefs={createDevicePrefs({
          storage: createLocalPrefsStorage(),
          theme: createThemeRoot(document.documentElement),
        })}
      />
    </StrictMode>,
  );
}
