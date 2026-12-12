import { SignOutButton } from '@features/account';
import type { SignOutReply } from '@shared/auth';
import { AuthApiError } from '@shared/auth';
import { AccountTestBed } from '@testing/AccountTestBed';
import type { FakeAuthSource } from '@testing/fakeAuthSource';
import { deferred, fakeAuthSource } from '@testing/fakeAuthSource';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

const STATUS_SERVER_ERROR = 500;
const TWO_SIGN_OUTS = 2;
const REFUSED: SignOutReply = {
  error: new AuthApiError('AuthApiError', 'refused', STATUS_SERVER_ERROR, undefined),
};

function renderButton(
  fake: FakeAuthSource,
  onConfirmed?: () => void,
  telemetry = recordingTelemetry().telemetry,
) {
  render(
    <AccountTestBed source={fake.source} telemetry={telemetry}>
      <SignOutButton onConfirmed={onConfirmed} />
    </AccountTestBed>,
  );
  return userEvent.setup();
}

function confirmGroup(): HTMLElement {
  return screen.getByRole('group', { name: 'Confirm sign out' });
}

describe('SignOutButton', () => {
  it('only offers to sign out at first and ends nothing', () => {
    const fake = fakeAuthSource();
    renderButton(fake);

    expect(screen.getByRole('button', { name: 'Sign out' })).toBeEnabled();
    expect(screen.queryByRole('group')).not.toBeInTheDocument();
    expect(fake.signOutCount()).toBe(0);
  });

  it('[settings.sign-out.open] [settings.sign-out.cancel] asks first, and cancel goes back without ending the session', async () => {
    const fake = fakeAuthSource();
    const recorded = recordingTelemetry();
    const user = renderButton(fake, undefined, recorded.telemetry);

    await user.click(screen.getByRole('button', { name: 'Sign out' }));
    expect(confirmGroup()).toHaveTextContent('Sign out of Altune?');
    await user.click(screen.getByRole('button', { name: 'Cancel' }));

    expect(performedActions(recorded)).toEqual([
      { action: 'settings.sign-out.open' },
      { action: 'settings.sign-out.cancel' },
    ]);
    expect(screen.queryByRole('group')).not.toBeInTheDocument();
    expect(fake.signOutCount()).toBe(0);
  });

  it('ends the session once the person confirms, once however often it is pressed', async () => {
    const reply = deferred<SignOutReply>();
    const fake = fakeAuthSource({ signOut: () => reply.promise });
    const user = renderButton(fake);
    await user.click(screen.getByRole('button', { name: 'Sign out' }));

    await user.click(screen.getByRole('button', { name: 'Sign out' }));
    const working = screen.getByRole('button', { name: 'Signing out…' });
    expect(working).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Cancel' })).toBeDisabled();
    await user.click(working);

    expect(fake.signOutCount()).toBe(1);
    reply.resolve({ error: null });
    expect(await screen.findByRole('button', { name: 'Sign out' })).toBeEnabled();
  });

  it('tells the owner once, only when the person confirms, never for the first tap or cancel', async () => {
    const reply = deferred<SignOutReply>();
    const fake = fakeAuthSource({ signOut: () => reply.promise });
    let confirmed = 0;
    const user = renderButton(fake, () => {
      confirmed += 1;
    });

    await user.click(screen.getByRole('button', { name: 'Sign out' }));
    await user.click(screen.getByRole('button', { name: 'Cancel' }));
    await user.click(screen.getByRole('button', { name: 'Sign out' }));
    expect(confirmed).toBe(0);

    await user.click(screen.getByRole('button', { name: 'Sign out' }));
    await user.click(screen.getByRole('button', { name: 'Signing out…' }));

    expect(confirmed).toBe(1);
    reply.resolve({ error: null });
  });

  it('says it failed, stays on screen and lets the person try again', async () => {
    let attempts = 0;
    const fake = fakeAuthSource({
      signOut: () => {
        attempts += 1;
        return Promise.resolve(attempts === 1 ? REFUSED : { error: null });
      },
    });
    const user = renderButton(fake);
    await user.click(screen.getByRole('button', { name: 'Sign out' }));
    await user.click(screen.getByRole('button', { name: 'Sign out' }));

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't sign you out. Try again.");
    expect(screen.getByRole('button', { name: 'Sign out' })).toBeEnabled();
    await user.click(screen.getByRole('button', { name: 'Sign out' }));

    expect(fake.signOutCount()).toBe(TWO_SIGN_OUTS);
    expect(await screen.findByRole('group')).not.toHaveTextContent("Couldn't sign you out");
  });

  it('says it failed when the sign-out call itself throws', async () => {
    const fake = fakeAuthSource({ signOut: () => Promise.reject(new Error('boom')) });
    const user = renderButton(fake);
    await user.click(screen.getByRole('button', { name: 'Sign out' }));

    await user.click(screen.getByRole('button', { name: 'Sign out' }));

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't sign you out");
  });
});
