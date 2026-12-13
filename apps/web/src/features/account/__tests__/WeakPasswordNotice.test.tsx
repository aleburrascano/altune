import { ResetPasswordScreen, SignInScreen, WeakPasswordNotice } from '@features/account';
import type { SignInReply } from '@shared/auth';
import { AccountTestBed } from '@testing/AccountTestBed';
import { expectAccessible } from '@testing/axe';
import { tokenBodyFactory } from '@testing/factories';
import { fakeAuthSource } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { act, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { describe, expect, it } from 'vitest';

function renderSignIn(weakPassword: boolean) {
  const session = tokenBodyFactory.build();
  const reply: SignInReply = { ok: true, session, weakPassword };
  const fake = fakeAuthSource({
    signIn: () => {
      fake.emit('SIGNED_IN', session);
      return Promise.resolve(reply);
    },
    updatePassword: () => Promise.resolve({ ok: true }),
  });
  render(
    <AccountTestBed source={fake.source}>
      <MemoryRouter initialEntries={['/sign-in']}>
        <WeakPasswordNotice />
        <Routes>
          <Route path="/sign-in" element={<SignInScreen />} />
          <Route path="/reset-password" element={<ResetPasswordScreen />} />
          <Route path="*" element={<p>landed home</p>} />
        </Routes>
      </MemoryRouter>
    </AccountTestBed>,
  );
  return Object.assign(userEvent.setup(), { fake, session });
}

async function signIn(user: ReturnType<typeof renderSignIn>) {
  await user.type(screen.getByLabelText('Email'), 'ada@example.com');
  await user.type(screen.getByLabelText('Password'), 'correct horse');
  await user.click(screen.getByRole('button', { name: 'Sign in' }));
}

describe('WeakPasswordNotice', () => {
  it('says the password is weak after a sign-in the server flagged, and offers to change it', async () => {
    const user = renderSignIn(true);

    await signIn(user);

    expect(await screen.findByText('Your password is weak')).toBeVisible();
    expect(screen.getByRole('link', { name: 'Change password' })).toHaveAttribute(
      'href',
      '/reset-password',
    );
  });

  it('a11y: the notice has no axe violations', async () => {
    const user = renderSignIn(true);
    await signIn(user);
    await screen.findByText('Your password is weak');

    await expectAccessible();
  });

  it('is announced from a status region that exists before the notice does', async () => {
    const user = renderSignIn(true);
    const region = screen.getByRole('status');
    expect(region).toBeEmptyDOMElement();

    await signIn(user);

    expect(await within(region).findByText('Your password is weak')).toBeVisible();
  });

  it('does not carry the warning to the next person who signs in on the same page', async () => {
    const user = renderSignIn(true);
    await signIn(user);
    await screen.findByText('Your password is weak');

    act(() => {
      user.fake.emit('SIGNED_OUT', null);
    });
    await waitFor(() => {
      expect(screen.queryByText('Your password is weak')).not.toBeInTheDocument();
    });
    act(() => {
      user.fake.emit('SIGNED_IN', user.session);
    });
    await flushPromises();

    expect(screen.queryByText('Your password is weak')).not.toBeInTheDocument();
  });

  it('stays quiet after a sign-in with a strong password', async () => {
    const user = renderSignIn(false);

    await signIn(user);

    expect(screen.queryByText('Your password is weak')).not.toBeInTheDocument();
  });

  it('opens the change form from the offer and is gone once the password is changed', async () => {
    const user = renderSignIn(true);
    await signIn(user);

    await user.click(await screen.findByRole('link', { name: 'Change password' }));
    expect(
      await screen.findByRole('heading', { name: 'Choose a new password' }),
    ).toBeInTheDocument();
    expect(screen.queryByText('Your password is weak')).not.toBeInTheDocument();
    await user.type(screen.getByLabelText('New password'), 'New-password-2');
    await user.type(screen.getByLabelText('Confirm new password'), 'New-password-2');
    await user.click(screen.getByRole('button', { name: 'Update password' }));

    expect(await screen.findByText('landed home')).toBeInTheDocument();
    expect(screen.queryByText('Your password is weak')).not.toBeInTheDocument();
  });
});
