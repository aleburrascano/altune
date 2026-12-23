import { ResetPasswordScreen } from '@features/account';
import { renderAccount } from '@features/account/__tests__/renderAccount';
import { recoveryEntryAt } from '@features/account/core/recoveryWindow';
import type { PasswordUpdateReply, UpdatePasswordFailureReason } from '@shared/auth';
import { wallNow } from '@shared/timing';
import { AccountTestBed } from '@testing/AccountTestBed';
import { expectAccessible } from '@testing/axe';
import type { FakeAuthSource } from '@testing/fakeAuthSource';
import { deferred, fakeAuthSource } from '@testing/fakeAuthSource';
import { eventTypes, performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { act, cleanup, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { describe, expect, it, vi } from 'vitest';

const RECOVERY_WINDOW_MS = 300_000;
const STRONG = 'New-password-2';
const TWO_CALLS = 2;

function renderReset(fake: FakeAuthSource, state: unknown = recoveryEntryAt(wallNow())) {
  render(
    <AccountTestBed source={fake.source}>
      <MemoryRouter initialEntries={[{ pathname: '/reset-password', state }]}>
        <Routes>
          <Route path="/reset-password" element={<ResetPasswordScreen />} />
          <Route path="*" element={<p>landed home</p>} />
        </Routes>
      </MemoryRouter>
    </AccountTestBed>,
  );
  return userEvent.setup();
}

async function fillAndSubmit(user: ReturnType<typeof renderReset>) {
  await user.type(screen.getByLabelText('New password'), STRONG);
  await user.type(screen.getByLabelText('Confirm new password'), STRONG);
  await user.click(screen.getByRole('button', { name: 'Update password' }));
}

describe('ResetPasswordScreen', () => {
  it('a11y: the reset-password form has no axe violations', async () => {
    renderReset(fakeAuthSource());
    await screen.findByRole('heading', { name: 'Choose a new password' });

    await expectAccessible();
  });

  it.each([[], null, {}, { recovery: false }, 'recovery'])(
    'refuses to show the form when the page was not reached from a reset link (state %j)',
    (state) => {
      renderReset(fakeAuthSource(), state);

      expect(screen.getByRole('heading', { name: "This link isn't valid" })).toBeInTheDocument();
      expect(screen.queryByLabelText('New password')).not.toBeInTheDocument();
      expect(screen.getByRole('link', { name: 'Request a new link' })).toHaveAttribute(
        'href',
        '/forgot-password',
      );
    },
  );

  it('refuses a reset link opened more than five minutes ago', () => {
    renderReset(fakeAuthSource(), recoveryEntryAt(wallNow() - RECOVERY_WINDOW_MS));

    expect(screen.getByRole('heading', { name: "This link isn't valid" })).toBeInTheDocument();
    expect(screen.queryByLabelText('New password')).not.toBeInTheDocument();
  });

  it('closes the form when the five minutes run out while it is open', () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] });
    try {
      renderReset(fakeAuthSource());
      expect(screen.getByLabelText('New password')).toBeInTheDocument();

      act(() => {
        vi.advanceTimersByTime(RECOVERY_WINDOW_MS - 1);
      });
      expect(screen.getByLabelText('New password')).toBeInTheDocument();

      act(() => {
        vi.advanceTimersByTime(1);
      });
      expect(screen.getByRole('heading', { name: "This link isn't valid" })).toBeInTheDocument();
    } finally {
      vi.useRealTimers();
    }
  });

  it('stops waiting for the five minutes once the person leaves the screen', () => {
    vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] });
    try {
      renderReset(fakeAuthSource());
      expect(vi.getTimerCount()).toBe(1);

      cleanup();

      expect(vi.getTimerCount()).toBe(0);
    } finally {
      vi.useRealTimers();
    }
  });

  it('asks for the password twice, with the rules, before it calls the server', async () => {
    const fake = fakeAuthSource();
    const user = renderReset(fake);
    await user.type(screen.getByLabelText('New password'), 'weak');
    await user.type(screen.getByLabelText('Confirm new password'), 'other');

    await user.click(screen.getByRole('button', { name: 'Update password' }));

    expect(fake.updates).toHaveLength(0);
    expect(screen.getByLabelText('New password')).toHaveAccessibleDescription(
      expect.stringContaining("doesn't meet the requirements"),
    );
    expect(screen.getByLabelText('Confirm new password')).toHaveAccessibleDescription(
      "Passwords don't match.",
    );
  });

  it('updates the password, ends the other sessions and goes home', async () => {
    const fake = fakeAuthSource({ updatePassword: () => Promise.resolve({ ok: true }) });
    const user = renderReset(fake);

    await fillAndSubmit(user);

    expect(await screen.findByText('landed home')).toBeInTheDocument();
    expect(fake.updates).toEqual([STRONG]);
    expect(fake.revokeCount()).toBe(1);
  });

  it('updates once however often it is pressed', async () => {
    const reply = deferred<PasswordUpdateReply>();
    const fake = fakeAuthSource({ updatePassword: () => reply.promise });
    const user = renderReset(fake);
    await user.type(screen.getByLabelText('New password'), STRONG);
    await user.type(screen.getByLabelText('Confirm new password'), `${STRONG}{Enter}`);

    const working = screen.getByRole('button', { name: 'Updating…' });
    expect(working).toBeDisabled();
    await user.click(working);

    expect(fake.updates).toHaveLength(1);
    reply.resolve({ ok: true });
    expect(await screen.findByText('landed home')).toBeInTheDocument();
  });

  it('tells the person when the other devices could not be signed out, after trying twice', async () => {
    const fake = fakeAuthSource({
      updatePassword: () => Promise.resolve({ ok: true }),
      revokeOthers: () => Promise.reject(new Error('offline')),
    });
    const user = renderReset(fake);

    await fillAndSubmit(user);

    expect(await screen.findByRole('heading', { name: 'Password updated' })).toBeInTheDocument();
    expect(screen.getByRole('alert')).toHaveTextContent("couldn't sign out your other devices");
    expect(fake.revokeCount()).toBe(TWO_CALLS);
    expect(screen.getByRole('link', { name: 'Continue to Altune' })).toHaveAttribute('href', '/');
  });

  it.each<[UpdatePasswordFailureReason, string]>([
    ['weak_password', 'Choose a stronger password.'],
    ['network', "Can't reach the server. Check your connection and try again."],
    ['too_many_attempts', 'Too many attempts. Wait a moment and try again.'],
    ['unknown', "Couldn't update your password. Please try again."],
  ])(
    'says what went wrong for %s, keeps the typing and does not end other sessions',
    async (reason, text) => {
      const fake = fakeAuthSource({ updatePassword: () => Promise.resolve({ ok: false, reason }) });
      const user = renderReset(fake);

      await fillAndSubmit(user);

      expect(await screen.findByRole('alert')).toHaveTextContent(text);
      expect(screen.getByLabelText('New password')).toHaveValue(STRONG);
      expect(fake.revokeCount()).toBe(0);
      expect(screen.getByRole('button', { name: 'Update password' })).toBeEnabled();
    },
  );

  it('says why the server finds the new password weak', async () => {
    const fake = fakeAuthSource({
      updatePassword: () =>
        Promise.resolve({ ok: false, reason: 'weak_password', weakReasons: ['length'] }),
    });
    const user = renderReset(fake);

    await fillAndSubmit(user);

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Choose a stronger password.');
    expect(within(alert).getByRole('listitem')).toHaveTextContent('It is too short.');
  });

  it('says so when the update call itself throws', async () => {
    const fake = fakeAuthSource({ updatePassword: () => Promise.reject(new Error('boom')) });
    const user = renderReset(fake);

    await fillAndSubmit(user);

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't update your password");
  });

  it('[password-recovery.password.submit] begins the password journey when the new password is sent', async () => {
    const recorded = recordingTelemetry();
    const user = renderAccount(
      fakeAuthSource({ updatePassword: () => Promise.resolve({ ok: true }) }),
      <ResetPasswordScreen />,
      { pathname: '/screen', state: recoveryEntryAt(wallNow()) },
      recorded.telemetry,
    );
    await user.type(screen.getByLabelText('New password'), STRONG);
    await user.type(screen.getByLabelText('Confirm new password'), STRONG);

    await user.click(screen.getByRole('button', { name: 'Update password' }));

    expect(eventTypes(recorded)).toContain('password_submitted');
  });

  it('[password-recovery.expired-link.leave] records the action when a new link is requested', async () => {
    const recorded = recordingTelemetry();
    const user = renderAccount(
      fakeAuthSource(),
      <ResetPasswordScreen />,
      '/screen',
      recorded.telemetry,
    );

    await user.click(screen.getByRole('link', { name: 'Request a new link' }));

    expect(performedActions(recorded)).toEqual([
      { action: 'password-recovery.expired-link.leave' },
    ]);
  });
});
