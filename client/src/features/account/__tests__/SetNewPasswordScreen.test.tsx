import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Slot } from 'expo-router';
import { renderRouter } from 'expo-router/testing-library';
import type { ReactElement } from 'react';
import { Text } from 'react-native';

import { SetNewPasswordScreen } from '@features/account/view/SetNewPasswordScreen';
import { authPortWrapper, createSupabaseAuthMock } from '@features/account/__tests__/authTestUtils';
import { flushPromises } from '@testing/flushPromises';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import { recordDialogs, type RecordedDialogs } from '@testing/recordDialogs';

const ROUTES = {
  index: SetNewPasswordScreen,
  library: () => <Text>library-screen</Text>,
};

const { updateUser, signOut } = createSupabaseAuthMock('updateUser', 'signOut');

function ScreenBesideRoutes(): ReactElement {
  return (
    <>
      <SetNewPasswordScreen />
      <Slot />
    </>
  );
}

let dialogs: RecordedDialogs;

beforeEach(() => {
  dialogs = recordDialogs();
  updateUser.mockResolvedValue({ data: { user: {} }, error: null });
  signOut.mockResolvedValue({ error: null });
});

function submitNewPassword(): void {
  fireEvent.changeText(screen.getByTestId('password-input'), 'Hunter2!pass');
  fireEvent.changeText(screen.getByTestId('confirm-input'), 'Hunter2!pass');
  fireEvent.press(screen.getByTestId('submit-button'));
}

describe('SetNewPasswordScreen', () => {
  it('warns that other devices may still be signed in, then routes to the library', async () => {
    recordLogs();
    signOut.mockResolvedValue({ error: { name: 'AuthApiError', status: 500, message: 'down' } });
    const router = renderRouter(ROUTES, {
      wrapper: authPortWrapper(undefined, undefined, dialogs),
    });

    submitNewPassword();

    await waitFor(() => expect(router.getPathname()).toBe('/library'));
    expect(dialogs.alerts).toEqual([
      [expect.any(String), expect.stringContaining('may still be signed in')],
    ]);
  });

  it('routes without a warning when the other sessions were revoked', async () => {
    const router = renderRouter(ROUTES, { wrapper: authPortWrapper() });

    submitNewPassword();

    await waitFor(() => expect(router.getPathname()).toBe('/library'));
    expect(updateUser).toHaveBeenCalledWith({ password: 'Hunter2!pass' });
    expect(dialogs.alerts).toEqual([]);
  });

  it('warns once and routes once, however often the screen re-renders after the update', async () => {
    recordLogs();
    signOut.mockResolvedValue({ error: { name: 'AuthApiError', status: 500, message: 'down' } });
    const router = renderRouter(
      {
        _layout: ScreenBesideRoutes,
        index: () => null,
        library: () => <Text>library-screen</Text>,
      },
      { wrapper: authPortWrapper(undefined, undefined, dialogs) },
    );

    submitNewPassword();
    await waitFor(() => expect(router.getPathname()).toBe('/library'));
    await waitFor(() => expect(dialogs.alerts).toHaveLength(1));
    fireEvent.changeText(screen.getByTestId('password-input'), 'Hunter2!pass2');
    fireEvent.changeText(screen.getByTestId('password-input'), 'Hunter2!pass3');
    await flushPromises();

    expect(dialogs.alerts).toHaveLength(1);
  });

  it('does not route before the update finishes', async () => {
    updateUser.mockReturnValue(new Promise(() => undefined));
    const router = renderRouter(ROUTES, { wrapper: authPortWrapper() });

    submitNewPassword();

    await waitFor(() => expect(updateUser).toHaveBeenCalledTimes(1));
    expect(router.getPathname()).toBe('/');
  });
});
