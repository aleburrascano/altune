import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import { describe, expect, it } from 'vitest';
import { AuthProvider } from '@shared/auth';
import { TelemetryProvider } from '@shared/telemetry';
import { AppRoutes } from '@/web/view/Routes';
import { fakeAuthSource, signedOutRead } from '@testing/fakeAuthSource';
import { ShellProviders } from '@testing/shellProviders';
import { recordingTelemetry } from '@testing/telemetryFakes';

const SIGNED_OUT_PLACES = [
  ['/', 'Sign in'],
  ['/sign-in', 'Sign in'],
  ['/sign-up', 'Create your account'],
  ['/forgot-password', 'Reset your password'],
  ['/reset-password', 'Sign in'],
  ['/nowhere', 'Sign in'],
] as const;

describe('screen views with no session', () => {
  it.each(SIGNED_OUT_PLACES)(
    'records nothing for a signed-out person at %s',
    async (path, heading) => {
      const { telemetry, screenViews, events } = recordingTelemetry();
      render(
        <AuthProvider source={fakeAuthSource({ session: signedOutRead() }).source}>
          <QueryClientProvider client={new QueryClient()}>
            <ShellProviders>
              <TelemetryProvider telemetry={telemetry}>
                <MemoryRouter initialEntries={[path]}>
                  <AppRoutes />
                </MemoryRouter>
              </TelemetryProvider>
            </ShellProviders>
          </QueryClientProvider>
        </AuthProvider>,
      );

      expect(await screen.findByRole('heading', { name: heading })).toBeInTheDocument();
      expect(screenViews).toEqual([]);
      expect(events).toEqual([]);
    },
  );
});
