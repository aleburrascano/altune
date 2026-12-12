import { ForgotPasswordScreen } from '@features/account';
import { renderAccount } from '@features/account/__tests__/renderAccount';
import type { TransientFailureReason, TransientReply } from '@shared/auth';
import { expectAccessible } from '@testing/axe';
import { deferred, fakeAuthSource } from '@testing/fakeAuthSource';
import { eventTypes, performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const EMAIL = 'ada@example.com';

describe('ForgotPasswordScreen', () => {
  it('a11y: the forgot-password screen has no axe violations', async () => {
    renderAccount(fakeAuthSource(), <ForgotPasswordScreen />);
    await screen.findByRole('heading', { name: 'Reset your password' });

    await expectAccessible();
  });

  it('asks for an email and offers a way back to sign in', () => {
    renderAccount(fakeAuthSource(), <ForgotPasswordScreen />);

    expect(screen.getByRole('heading', { name: 'Reset your password' })).toBeInTheDocument();
    expect(screen.getByLabelText('Email')).toHaveAttribute('autocomplete', 'email');
    expect(screen.getByRole('link', { name: 'Back to sign in' })).toHaveAttribute(
      'href',
      '/sign-in',
    );
  });

  it('asks for a valid email before it calls the server', async () => {
    const fake = fakeAuthSource();
    const user = renderAccount(fake, <ForgotPasswordScreen />);
    await user.type(screen.getByLabelText('Email'), 'ada');

    await user.click(screen.getByRole('button', { name: 'Send reset link' }));

    expect(fake.resets).toHaveLength(0);
    expect(screen.getByLabelText('Email')).toHaveAccessibleDescription(
      'Enter a valid email address.',
    );
  });

  it('sends the trimmed email and says the same thing whether or not the account exists', async () => {
    const fake = fakeAuthSource({ reset: () => Promise.resolve({ ok: true }) });
    const user = renderAccount(fake, <ForgotPasswordScreen />);
    await user.type(screen.getByLabelText('Email'), `  ${EMAIL} `);

    await user.click(screen.getByRole('button', { name: 'Send reset link' }));

    expect(fake.resets).toEqual([EMAIL]);
    expect(await screen.findByRole('status')).toHaveTextContent(
      "If an account exists for that email, we've sent a reset link.",
    );
    expect(screen.getByRole('link', { name: 'Back to sign in' })).toBeInTheDocument();
  });

  it('sends one request however often it is pressed', async () => {
    const reply = deferred<TransientReply>();
    const fake = fakeAuthSource({ reset: () => reply.promise });
    const user = renderAccount(fake, <ForgotPasswordScreen />);
    await user.type(screen.getByLabelText('Email'), `${EMAIL}{Enter}`);

    const working = screen.getByRole('button', { name: 'Sending…' });
    expect(working).toBeDisabled();
    await user.click(working);
    await user.type(screen.getByLabelText('Email'), '{Enter}');

    expect(fake.resets).toHaveLength(1);
    reply.resolve({ ok: true });
    expect(await screen.findByRole('status')).toBeInTheDocument();
  });

  it.each<[TransientFailureReason, string]>([
    ['network', "Can't reach the server. Check your connection and try again."],
    ['too_many_attempts', 'Too many attempts. Wait a moment and try again.'],
    ['unknown', "Couldn't send the reset email. Please try again."],
  ])('says what went wrong for %s and keeps the email', async (reason, text) => {
    const fake = fakeAuthSource({ reset: () => Promise.resolve({ ok: false, reason }) });
    const user = renderAccount(fake, <ForgotPasswordScreen />);
    await user.type(screen.getByLabelText('Email'), EMAIL);

    await user.click(screen.getByRole('button', { name: 'Send reset link' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(text);
    expect(screen.getByLabelText('Email')).toHaveValue(EMAIL);
    expect(screen.getByRole('button', { name: 'Send reset link' })).toBeEnabled();
  });

  it('says so when the call itself throws', async () => {
    const fake = fakeAuthSource({ reset: () => Promise.reject(new Error('boom')) });
    const user = renderAccount(fake, <ForgotPasswordScreen />);
    await user.type(screen.getByLabelText('Email'), `${EMAIL}{Enter}`);

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't send the reset email");
  });

  it('[password-recovery.request.submit] begins the recovery journey when the email is sent', async () => {
    const recorded = recordingTelemetry();
    const user = renderAccount(
      fakeAuthSource({ reset: () => Promise.resolve({ ok: true }) }),
      <ForgotPasswordScreen />,
      '/screen',
      recorded.telemetry,
    );
    await user.type(screen.getByLabelText('Email'), EMAIL);

    await user.click(screen.getByRole('button', { name: 'Send reset link' }));

    expect(eventTypes(recorded)).toContain('recover_submitted');
  });

  it('[password-recovery.sign-in.open] records the action when the way back to sign in is followed', async () => {
    const recorded = recordingTelemetry();
    const user = renderAccount(
      fakeAuthSource(),
      <ForgotPasswordScreen />,
      '/screen',
      recorded.telemetry,
    );

    await user.click(screen.getByRole('link', { name: 'Back to sign in' }));

    expect(performedActions(recorded)).toEqual([{ action: 'password-recovery.sign-in.open' }]);
  });
});
