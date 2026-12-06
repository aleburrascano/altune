import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import { appAuthParts, createAuthClient } from '@shared/auth';
import type { AuthClientParts } from '@shared/auth';
import { App } from '@/web/view/App';

export function mount(
  container: HTMLElement,
  origin: string,
  parts: AuthClientParts = appAuthParts(),
): void {
  const source = createAuthClient({ origin }, parts);
  createRoot(container).render(
    <StrictMode>
      <App source={source} />
    </StrictMode>,
  );
}
