import { SignInScreen } from '@features/account';
import type { SignInFailureReason, SignInReply } from '@shared/auth';
import { AuthProvider } from '@shared/auth';
import { expectAccessible } from '@testing/axe';
import { tokenBodyFactory } from '@testing/factories';
import type { FakeAuthSource } from '@testing/fakeAuthSource';
import { deferred, fakeAuthSource } from '@testing/fakeAuthSource';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { describe, expect, it } from 'vitest';

const ONE_HOUR_S = 3600;
const FAR_FUTURE_EXPIRY_S = 4_102_444_800;

const TWO_SIGN_INS = 2;

const SIGNED_IN: SignInReply = {
  ok: true,
  session: tokenBodyFactory.build({
    access_token: 'access-1',
    expires_in: ONE_HOUR_S,
    expires_at: FAR_FUTURE_EXPIRY_S,
  }),
};

function renderScreen(fake: FakeAuthSource) {
  render(
    <AuthProvider source={fake.source}>
      <MemoryRouter>
        <SignInScreen />
      </MemoryRouter>
    </AuthProvider>,
  );
  return userEvent.setup();
}

function emailField(): HTMLElement {
  return screen.getByLabelText('Email');
}

function passwordField(): HTMLElement {
  return screen.getByLabelText('Password');
}

async function fillAndSubmit(user: ReturnType<typeof userEvent.setup>): Promise<void> {
  await user.type(emailField(), 'ada@example.com');
  await user.type(passwordField(), 'correct horse');
  await user.click(screen.getByRole('button', { name: 'Sign in' }));
}

describe('SignInScreen', () => {
  it('a11y: the sign-in screen has no axe violations', async () => {
    renderScreen(fakeAuthSource());
    await screen.findByRole('heading', { name: 'Sign in' });

    await expectAccessible();
  });

  it('offers a labelled email field, a labelled password field and a sign-in button', () => {
    renderScreen(fakeAuthSource());

    expect(screen.getByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
    expect(emailField()).toHaveAttribute('type', 'email');
    expect(emailField()).toHaveAttribute('autocomplete', 'email');
    expect(passwordField()).toHaveAttribute('type', 'password');
    expect(passwordField()).toHaveAttribute('autocomplete', 'current-password');
    expect(screen.getByRole('button', { name: 'Sign in' })).toBeEnabled();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('signs in with the email and the password as typed', async () => {
    const fake = fakeAuthSource({ signIn: () => Promise.resolve(SIGNED_IN) });
    const user = renderScreen(fake);

    await fillAndSubmit(user);

    expect(fake.signIns).toEqual([{ email: 'ada@example.com', password: 'correct horse' }]);
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('submits from the keyboard with Enter', async () => {
    const fake = fakeAuthSource({ signIn: () => Promise.resolve(SIGNED_IN) });
    const user = renderScreen(fake);
    await user.type(emailField(), 'ada@example.com');
    await user.type(passwordField(), 'correct horse{Enter}');

    expect(fake.signIns).toHaveLength(1);
  });

  it('shows it is working and runs the sign-in once however often it is pressed', async () => {
    const reply = deferred<SignInReply>();
    const fake = fakeAuthSource({ signIn: () => reply.promise });
    const user = renderScreen(fake);
    await user.type(emailField(), 'ada@example.com');
    await user.type(passwordField(), 'correct horse{Enter}');

    const working = screen.getByRole('button', { name: 'Signing in…' });
    expect(working).toBeDisabled();
    await user.type(passwordField(), '{Enter}');
    await user.click(working);

    expect(fake.signIns).toHaveLength(1);
    reply.resolve(SIGNED_IN);
    expect(await screen.findByRole('button', { name: 'Sign in' })).toBeEnabled();
  });

  it.each<[SignInFailureReason, string]>([
    ['invalid_credentials', 'Email or password is incorrect.'],
    [
      'email_not_confirmed',
      'Confirm your email first. Check your inbox for the confirmation link, then sign in.',
    ],
    ['network', "Can't reach the server. Check your connection and try again."],
    ['too_many_attempts', 'Too many attempts. Wait a moment and try again.'],
    ['unknown', "Couldn't sign you in. Please try again."],
  ])('says what went wrong for %s', async (reason, text) => {
    const fake = fakeAuthSource({ signIn: () => Promise.resolve({ ok: false, reason }) });
    const user = renderScreen(fake);

    await fillAndSubmit(user);

    expect(await screen.findByRole('alert')).toHaveTextContent(text);
  });

  it('keeps what was typed after a failure and lets the person try again', async () => {
    let attempts = 0;
    const fake = fakeAuthSource({
      signIn: () => {
        attempts += 1;
        return Promise.resolve<SignInReply>(
          attempts === 1 ? { ok: false, reason: 'network' } : SIGNED_IN,
        );
      },
    });
    const user = renderScreen(fake);
    await fillAndSubmit(user);
    await screen.findByRole('alert');

    expect(emailField()).toHaveValue('ada@example.com');
    expect(passwordField()).toHaveValue('correct horse');
    await user.click(screen.getByRole('button', { name: 'Sign in' }));

    expect(fake.signIns).toHaveLength(TWO_SIGN_INS);
    expect(await screen.findByRole('button', { name: 'Sign in' })).toBeEnabled();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('says so, and keeps what was typed, when the sign-in call itself throws', async () => {
    const fake = fakeAuthSource({ signIn: () => Promise.reject(new Error('boom')) });
    const user = renderScreen(fake);

    await fillAndSubmit(user);

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't sign you in");
    expect(passwordField()).toHaveValue('correct horse');
  });

  it('asks for a valid email before it calls the server', async () => {
    const fake = fakeAuthSource();
    const user = renderScreen(fake);
    await user.type(emailField(), 'ada');
    await user.type(passwordField(), 'correct horse');

    await user.click(screen.getByRole('button', { name: 'Sign in' }));

    expect(fake.signIns).toHaveLength(0);
    expect(emailField()).toHaveAccessibleDescription('Enter a valid email address.');
    expect(emailField()).toBeInvalid();
    expect(passwordField()).toBeValid();
  });

  it('asks for the password, and stops asking once it is typed', async () => {
    const fake = fakeAuthSource({ signIn: () => Promise.resolve(SIGNED_IN) });
    const user = renderScreen(fake);
    await user.type(emailField(), 'ada@example.com');

    await user.click(screen.getByRole('button', { name: 'Sign in' }));
    expect(passwordField()).toHaveAccessibleDescription('Enter your password.');

    await user.type(passwordField(), 'x');
    expect(passwordField()).toBeValid();
    expect(fake.signIns).toHaveLength(0);
  });
});
