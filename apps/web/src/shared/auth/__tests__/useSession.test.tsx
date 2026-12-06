import { renderHook, waitFor } from '@testing-library/react';
import type { ReactNode } from 'react';
import { describe, expect, it } from 'vitest';
import { AuthProvider, useSession } from '@shared/auth';
import type { AuthSession, CurrentSession } from '@shared/auth';
import { deferred, fakeAuthSource, signedOutRead } from '@testing/fakeAuthSource';
import type { FakeAuthSource } from '@testing/fakeAuthSource';
import { tokenBodyFactory, userBodyFactory } from '@testing/factories';

const ONE_HOUR_S = 3600;
const FAR_FUTURE_EXPIRY_S = 4_102_444_800;

const SIGNED_IN: AuthSession = tokenBodyFactory.build({
  access_token: 'access-1',
  expires_in: ONE_HOUR_S,
  expires_at: FAR_FUTURE_EXPIRY_S,
  user: userBodyFactory.build({ id: 'user-1', email: 'ada@example.com' }),
});

interface WrapperProps {
  children: ReactNode;
}

function renderSession(fake: FakeAuthSource) {
  function Wrapper({ children }: WrapperProps) {
    return <AuthProvider source={fake.source}>{children}</AuthProvider>;
  }
  return renderHook(() => useSession(), { wrapper: Wrapper });
}

describe('useSession', () => {
  it('is loading until the first read answers', async () => {
    const read = deferred<CurrentSession>();
    const { result } = renderSession(fakeAuthSource({ session: read.promise }));

    expect(result.current).toEqual({ status: 'loading' });

    read.resolve({ session: SIGNED_IN, error: null });
    await waitFor(() => {
      expect(result.current.status).toBe('signed-in');
    });
  });

  it('is signed in with the session the read returns', async () => {
    const { result } = renderSession(
      fakeAuthSource({ session: Promise.resolve({ session: SIGNED_IN, error: null }) }),
    );

    await waitFor(() => {
      expect(result.current).toEqual({ status: 'signed-in', session: SIGNED_IN });
    });
  });

  it('is signed out when there is no session', async () => {
    const { result } = renderSession(fakeAuthSource({ session: signedOutRead() }));

    await waitFor(() => {
      expect(result.current).toEqual({ status: 'signed-out' });
    });
  });

  it('is signed out when the first read fails, so the sign-in screen can show', async () => {
    const { result } = renderSession(
      fakeAuthSource({ session: Promise.reject(new Error('offline')) }),
    );

    await waitFor(() => {
      expect(result.current).toEqual({ status: 'signed-out' });
    });
  });

  it('follows the auth events after the first read', async () => {
    const fake = fakeAuthSource({ session: signedOutRead() });
    const { result } = renderSession(fake);
    await waitFor(() => {
      expect(result.current.status).toBe('signed-out');
    });

    fake.emit('SIGNED_IN', SIGNED_IN);
    await waitFor(() => {
      expect(result.current).toEqual({ status: 'signed-in', session: SIGNED_IN });
    });

    fake.emit('SIGNED_OUT', null);
    await waitFor(() => {
      expect(result.current).toEqual({ status: 'signed-out' });
    });
  });

  it('stops listening when the page unmounts', () => {
    const fake = fakeAuthSource({ session: signedOutRead() });
    const { unmount } = renderSession(fake);
    expect(fake.listenerCount()).toBe(1);

    unmount();

    expect(fake.listenerCount()).toBe(0);
  });

  it('ignores a read that answers after it unmounted', async () => {
    const read = deferred<CurrentSession>();
    const { result, unmount } = renderSession(fakeAuthSource({ session: read.promise }));

    unmount();
    read.resolve({ session: SIGNED_IN, error: null });
    await read.promise;

    expect(result.current).toEqual({ status: 'loading' });
  });

  it('needs an AuthProvider above it', () => {
    expect(() => renderHook(() => useSession())).toThrow('useAuthSource needs an AuthProvider');
  });
});
