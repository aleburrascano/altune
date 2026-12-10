import type { ReactNode } from 'react';
import type { Session } from '@testing/typedDoubles';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { renderHook, waitFor } from '@testing-library/react-native';

import { useSession } from '@shared/auth';
import { scriptedAuth, type ScriptedAuth } from '@testing/scriptedAuth';
import { TestServices } from '@testing/test/services';
import { rawUser } from '@testing/typedDoubles';

const USER_A = rawUser({ id: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa' });
const USER_B = rawUser({ id: 'bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb' });
const MS_PER_SECOND = 1000;
const SESSION_SECONDS = 3600;

interface WrapperProps {
  children: ReactNode;
}

interface SwitchableSession {
  auth: ScriptedAuth;
  switchToB: () => void;
  unmount: () => void;
}

function sessionFor(user: Session['user'], token: string): Session {
  const nowSeconds = Math.floor(Date.now() / MS_PER_SECOND);
  return {
    access_token: token,
    refresh_token: `${token}-refresh`,
    expires_at: nowSeconds + SESSION_SECONDS,
    expires_in: SESSION_SECONDS,
    token_type: 'bearer',
    user,
  };
}

export async function signInAsA(): Promise<SwitchableSession> {
  const auth = scriptedAuth(sessionFor(USER_A, 'token-a'));
  const queryClient = new QueryClient();
  const session = renderHook(() => useSession(), {
    wrapper: ({ children }: WrapperProps) => (
      <TestServices auth={auth.appAuth}>
        <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
      </TestServices>
    ),
  });
  await waitFor(() => expect(session.result.current.status).toBe('signed-in'));
  return {
    auth,
    switchToB: () => auth.switchTo(sessionFor(USER_B, 'token-b')),
    unmount: session.unmount,
  };
}
