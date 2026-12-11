import { SignInScreen } from '@features/account';
import { renderAccount } from '@features/account/__tests__/renderAccount';
import type { TransientFailureReason, TransientReply } from '@shared/auth';
import { deferred, fakeAuthSource } from '@testing/fakeAuthSource';
import { act, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

describe('Continue with Google', () => {
  it('starts the Google sign-in once however often it is pressed, and says it is working', async () => {
    const reply = deferred<TransientReply>();
    const fake = fakeAuthSource({ oauth: () => reply.promise });
    const user = renderAccount(fake, <SignInScreen />);

    await user.click(screen.getByRole('button', { name: 'Continue with Google' }));
    const working = screen.getByRole('button', { name: 'Opening Google…' });
    await user.click(working);

    expect(working).toBeDisabled();
    expect(fake.oauths).toEqual(['google']);
    reply.resolve({ ok: true });
    expect(await screen.findByRole('button', { name: 'Continue with Google' })).toBeEnabled();
  });

  it('can be pressed again when the page comes back from the browser cache', async () => {
    const reply = deferred<TransientReply>();
    const fake = fakeAuthSource({ oauth: () => reply.promise });
    const user = renderAccount(fake, <SignInScreen />);
    await user.click(screen.getByRole('button', { name: 'Continue with Google' }));
    expect(screen.getByRole('button', { name: 'Opening Google…' })).toBeDisabled();

    act(() => {
      window.dispatchEvent(new PageTransitionEvent('pageshow', { persisted: true }));
    });

    expect(screen.getByRole('button', { name: 'Continue with Google' })).toBeEnabled();
    await user.click(screen.getByRole('button', { name: 'Continue with Google' }));
    expect(fake.oauths).toEqual(['google', 'google']);
  });

  it('stays pending on a page show that is not a return from the cache', async () => {
    const reply = deferred<TransientReply>();
    const fake = fakeAuthSource({ oauth: () => reply.promise });
    const user = renderAccount(fake, <SignInScreen />);
    await user.click(screen.getByRole('button', { name: 'Continue with Google' }));

    act(() => {
      window.dispatchEvent(new PageTransitionEvent('pageshow', { persisted: false }));
    });

    expect(screen.getByRole('button', { name: 'Opening Google…' })).toBeDisabled();
  });

  it.each<[TransientFailureReason, string]>([
    ['network', "Can't reach the server. Check your connection and try again."],
    ['too_many_attempts', 'Too many attempts. Wait a moment and try again.'],
    ['unknown', "Couldn't sign in with that provider. Please try again."],
  ])('says what went wrong for %s and can be pressed again', async (reason, text) => {
    const fake = fakeAuthSource({ oauth: () => Promise.resolve({ ok: false, reason }) });
    const user = renderAccount(fake, <SignInScreen />);

    await user.click(screen.getByRole('button', { name: 'Continue with Google' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(text);
    expect(screen.getByRole('button', { name: 'Continue with Google' })).toBeEnabled();
  });

  it('says so when starting the sign-in throws', async () => {
    const fake = fakeAuthSource({ oauth: () => Promise.reject(new Error('no crypto')) });
    const user = renderAccount(fake, <SignInScreen />);

    await user.click(screen.getByRole('button', { name: 'Continue with Google' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      "Couldn't sign in with that provider",
    );
  });

  it('is offered next to links to sign up and to reset a password', () => {
    renderAccount(fakeAuthSource(), <SignInScreen />);

    expect(screen.getByRole('link', { name: 'Sign up' })).toHaveAttribute('href', '/sign-up');
    expect(screen.getByRole('link', { name: 'Forgot password?' })).toHaveAttribute(
      'href',
      '/forgot-password',
    );
  });
});
