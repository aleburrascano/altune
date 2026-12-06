import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { QueryClient } from '@tanstack/react-query';
import { appAuthParts, createAuthClient } from '@shared/auth';
import type { AuthClientParts } from '@shared/auth';
import { createLibraryPorts } from '@/web/wiring/libraryPorts';
import { createClient } from '@/web/wiring/client';
import { createSearchPorts } from '@/web/wiring/searchPorts';
import { App } from '@/web/view/App';

export function mount(
  container: HTMLElement,
  origin: string,
  parts: AuthClientParts = appAuthParts(),
): void {
  const source = createAuthClient({ origin }, parts);
  const queries = new QueryClient();
  source.onAuthStateChange((event) => {
    if (event === 'SIGNED_OUT') queries.clear();
  });
  const client = createClient(origin, source, parts.fetch);
  createRoot(container).render(
    <StrictMode>
      <App
        source={source}
        queries={queries}
        searchPorts={createSearchPorts(client)}
        libraryPorts={createLibraryPorts(client)}
      />
    </StrictMode>,
  );
}
