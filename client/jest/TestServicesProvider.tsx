import type { ReactNode } from 'react';

import { AuthProvider, type AppAuth, type SessionExpiry } from '@shared/auth';
import { SessionLifecycleProvider, type SessionLifecycle } from '@shared/session';
import { testAppAuth, testExpiry, testLifecycle } from '@testing/testSession';

interface TestServicesProps {
  lifecycle?: SessionLifecycle | undefined;
  auth?: AppAuth | undefined;
  expiry?: SessionExpiry | undefined;
  children?: ReactNode;
}

export function TestServices({
  lifecycle = testLifecycle,
  auth = testAppAuth,
  expiry = testExpiry,
  children,
}: TestServicesProps) {
  return (
    <SessionLifecycleProvider lifecycle={lifecycle}>
      <AuthProvider source={auth.source} expiry={expiry}>
        {children}
      </AuthProvider>
    </SessionLifecycleProvider>
  );
}
