import { SignUpScreen } from '@features/account';
import { renderAccount } from '@features/account/__tests__/renderAccount';
import type { SignUpFailureReason, SignUpReply } from '@shared/auth';
import { expectAccessible } from '@testing/axe';
import { deferred, fakeAuthSource } from '@testing/fakeAuthSource';
import { eventTypes, performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const EMAIL = 'ada@example.com';
const STRONG = 'Correct-horse-1';
const CONFIRMING: SignUpReply = { ok: true, outcome: 'awaiting-confirmation' };

const TWO_CALLS = 2;

type Typist = ReturnType<typeof renderAccount>;

async function fill(user: Typist, password = STRONG, confirm = STRONG) {
  await user.type(screen.getByLabelText('Email'), EMAIL);
  await user.type(screen.getByLabelText('Password'), password);
  await user.type(screen.getByLabelText('Confirm password'), confirm);
}

describe('SignUpScreen', () => {
  it('a11y: the sign-up screen has no axe violations', async () => {
    renderAccount(fakeAuthSource(), <SignUpScreen />);
    await screen.findByRole('heading', { name: 'Create your account' });

    await expectAccessible();
  });

  it('offers labelled fields, the password rules, Google and a way back to sign in', () => {
    renderAccount(fakeAuthSource(), <SignUpScreen />);

    expect(screen.getByRole('heading', { name: 'Create your account' })).toBeInTheDocument();
    expect(screen.getByLabelText('Password')).toHaveAccessibleDescription(
      expect.stringContaining('8+ characters'),
    );
    expect(screen.getByLabelText('Password')).toHaveAttribute('autocomplete', 'new-password');
    expect(screen.getByRole('button', { name: 'Continue with Google' })).toBeEnabled();
    expect(screen.getByRole('link', { name: 'Sign in' })).toHaveAttribute('href', '/sign-in');
  });

  it('signs up with the email and password as typed and asks to check the inbox', async () => {
    const fake = fakeAuthSource({ signUp: () => Promise.resolve(CONFIRMING) });
    const user = renderAccount(fake, <SignUpScreen />);
    await fill(user);

    await user.click(screen.getByRole('button', { name: 'Sign up' }));

    expect(fake.signUps).toEqual([{ email: EMAIL, password: STRONG }]);
    expect(await screen.findByRole('heading', { name: 'Check your email' })).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('confirm your account');
  });

  it('asks for every field before it calls the server', async () => {
    const fake = fakeAuthSource();
    const user = renderAccount(fake, <SignUpScreen />);
    await user.type(screen.getByLabelText('Email'), 'ada');
    await user.type(screen.getByLabelText('Password'), 'weak');
    await user.type(screen.getByLabelText('Confirm password'), 'other');

    await user.click(screen.getByRole('button', { name: 'Sign up' }));

    expect(fake.signUps).toHaveLength(0);
    expect(screen.getByLabelText('Email')).toHaveAccessibleDescription(
      'Enter a valid email address.',
    );
    expect(screen.getByLabelText('Password')).toHaveAccessibleDescription(
      expect.stringContaining("doesn't meet the requirements"),
    );
    expect(screen.getByLabelText('Confirm password')).toHaveAccessibleDescription(
      "Passwords don't match.",
    );
  });

  it('shows it is working and signs up once however often it is pressed', async () => {
    const reply = deferred<SignUpReply>();
    const fake = fakeAuthSource({ signUp: () => reply.promise });
    const user = renderAccount(fake, <SignUpScreen />);
    await fill(user);
    await user.type(screen.getByLabelText('Confirm password'), '{Enter}');

    const working = screen.getByRole('button', { name: 'Signing up…' });
    expect(working).toBeDisabled();
    await user.type(screen.getByLabelText('Confirm password'), '{Enter}');
    await user.click(working);

    expect(fake.signUps).toHaveLength(1);
    reply.resolve(CONFIRMING);
    expect(await screen.findByRole('heading', { name: 'Check your email' })).toBeInTheDocument();
  });

  it.each<[SignUpFailureReason, string]>([
    ['network', "Can't reach the server. Check your connection and try again."],
    ['too_many_attempts', 'Too many attempts. Wait a moment and try again.'],
    ['signup_disabled', 'Sign-ups are closed right now.'],
    ['weak_password', 'Choose a stronger password.'],
    ['already_registered', "Couldn't create your account. Please try again."],
    ['unknown', "Couldn't create your account. Please try again."],
  ])(
    'says what went wrong for %s, without saying the credentials are wrong',
    async (reason, text) => {
      const fake = fakeAuthSource({ signUp: () => Promise.resolve({ ok: false, reason }) });
      const user = renderAccount(fake, <SignUpScreen />);
      await fill(user);

      await user.click(screen.getByRole('button', { name: 'Sign up' }));

      const alert = await screen.findByRole('alert');
      expect(alert).toHaveTextContent(text);
      expect(alert).not.toHaveTextContent('incorrect');
    },
  );

  it('says why the server finds the password weak, one line per reason it sent', async () => {
    const fake = fakeAuthSource({
      signUp: () =>
        Promise.resolve({
          ok: false,
          reason: 'weak_password',
          weakReasons: ['length', 'characters'],
        }),
    });
    const user = renderAccount(fake, <SignUpScreen />);
    await fill(user);

    await user.click(screen.getByRole('button', { name: 'Sign up' }));

    const alert = await screen.findByRole('alert');
    const lines = within(alert).getAllByRole('listitem');
    expect(lines.map((line) => line.textContent)).toEqual([
      'It is too short.',
      'It is missing a kind of character the server requires.',
    ]);
    expect(alert).toHaveTextContent('Choose a stronger password.');
  });

  it('shows every reason, even when the server repeats one', async () => {
    const fake = fakeAuthSource({
      signUp: () =>
        Promise.resolve({
          ok: false,
          reason: 'weak_password',
          weakReasons: ['length', 'length'],
        }),
    });
    const user = renderAccount(fake, <SignUpScreen />);
    await fill(user);

    await user.click(screen.getByRole('button', { name: 'Sign up' }));

    const alert = await screen.findByRole('alert');
    expect(
      within(alert)
        .getAllByRole('listitem')
        .map((line) => line.textContent),
    ).toEqual(['It is too short.', 'It is too short.']);
  });

  it('shows a reason it has no words for in a generic line instead of dropping it', async () => {
    const fake = fakeAuthSource({
      signUp: () =>
        Promise.resolve({
          ok: false,
          reason: 'weak_password',
          weakReasons: ['pwned', '<b>x</b>'],
        }),
    });
    const user = renderAccount(fake, <SignUpScreen />);
    await fill(user);

    await user.click(screen.getByRole('button', { name: 'Sign up' }));

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('It does not meet a requirement (code: pwned).');
    expect(alert).toHaveTextContent('(code: <b>x</b>)');
    expect(alert.querySelector('b')).toBeNull();
  });

  it('keeps what was typed after a failure and can try again', async () => {
    let attempts = 0;
    const fake = fakeAuthSource({
      signUp: () => {
        attempts += 1;
        return Promise.resolve<SignUpReply>(
          attempts === 1 ? { ok: false, reason: 'network' } : CONFIRMING,
        );
      },
    });
    const user = renderAccount(fake, <SignUpScreen />);
    await fill(user);
    await user.click(screen.getByRole('button', { name: 'Sign up' }));
    await screen.findByRole('alert');

    expect(screen.getByLabelText('Email')).toHaveValue(EMAIL);
    expect(screen.getByLabelText('Password')).toHaveValue(STRONG);
    await user.click(screen.getByRole('button', { name: 'Sign up' }));

    expect(await screen.findByRole('heading', { name: 'Check your email' })).toBeInTheDocument();
    expect(fake.signUps).toHaveLength(TWO_CALLS);
  });

  it('says so when the call itself throws, and keeps what was typed', async () => {
    const fake = fakeAuthSource({ signUp: () => Promise.reject(new Error('boom')) });
    const user = renderAccount(fake, <SignUpScreen />);
    await fill(user);

    await user.click(screen.getByRole('button', { name: 'Sign up' }));

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't create your account");
    expect(screen.getByLabelText('Password')).toHaveValue(STRONG);
  });

  it('[sign-up.form.submit] begins the sign-up journey when the form is sent', async () => {
    const recorded = recordingTelemetry();
    const user = renderAccount(
      fakeAuthSource({
        signUp: () => Promise.resolve({ ok: true, outcome: 'awaiting-confirmation' }),
      }),
      <SignUpScreen />,
      '/screen',
      recorded.telemetry,
    );
    await user.type(screen.getByLabelText('Email'), EMAIL);
    await user.type(screen.getByLabelText('Password'), STRONG);
    await user.type(screen.getByLabelText('Confirm password'), STRONG);

    await user.click(screen.getByRole('button', { name: 'Sign up' }));

    expect(eventTypes(recorded)).toContain('signup_submitted');
  });

  it('[sign-up.google.start] records the action when Google is chosen', async () => {
    const recorded = recordingTelemetry();
    const user = renderAccount(fakeAuthSource(), <SignUpScreen />, '/screen', recorded.telemetry);

    await user.click(screen.getByRole('button', { name: 'Continue with Google' }));

    expect(performedActions(recorded)).toEqual([{ action: 'sign-up.google.start' }]);
  });

  it('[sign-up.sign-in.open] records the action when the sign-in link is followed', async () => {
    const recorded = recordingTelemetry();
    const user = renderAccount(fakeAuthSource(), <SignUpScreen />, '/screen', recorded.telemetry);

    await user.click(screen.getByRole('link', { name: 'Sign in' }));

    expect(performedActions(recorded)).toEqual([{ action: 'sign-up.sign-in.open' }]);
  });

  it('[sign-up.notice.leave] records the action when the person leaves the check-your-email notice', async () => {
    const recorded = recordingTelemetry();
    const user = renderAccount(
      fakeAuthSource({
        signUp: () => Promise.resolve({ ok: true, outcome: 'awaiting-confirmation' }),
      }),
      <SignUpScreen />,
      '/screen',
      recorded.telemetry,
    );
    await user.type(screen.getByLabelText('Email'), EMAIL);
    await user.type(screen.getByLabelText('Password'), STRONG);
    await user.type(screen.getByLabelText('Confirm password'), STRONG);
    await user.click(screen.getByRole('button', { name: 'Sign up' }));

    await user.click(await screen.findByRole('link', { name: 'Back to sign in' }));

    expect(performedActions(recorded)).toEqual([{ action: 'sign-up.notice.leave' }]);
  });
});
