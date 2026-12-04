import { QueryClient } from '@tanstack/react-query';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react-native';

import { makeWrapper } from '@testing/makeWrapper';
import { rawSession } from '@testing/typedDoubles';
import { scriptedAuth } from '@testing/scriptedAuth';
import { SettingsRoute } from '@/mobile';

const HTTP_BAD_GATEWAY = 502;

function renderSettings() {
  const auth = scriptedAuth(
    rawSession({ access_token: 'tok', user: { id: 'u1', email: 'ada@example.com' } }),
    () => ({ error: { message: 'bad gateway', status: HTTP_BAD_GATEWAY } }),
  );
  return render(<SettingsRoute />, { wrapper: makeWrapper(new QueryClient(), auth.appAuth) });
}

async function failSignOut() {
  fireEvent.press(screen.getByTestId('settings-sign-out'));
  fireEvent.press(screen.getByTestId('settings-confirm-sign-out-confirm'));
  await waitFor(() => expect(screen.getByText('Failed')).toBeTruthy());
}

describe('SettingsRoute account', () => {
  it('shows the signed-in email from the real session', async () => {
    renderSettings();

    expect(await screen.findByText('ada@example.com')).toBeTruthy();
  });

  it('forgets a failed sign-out when the settings screen is closed and opened again', async () => {
    const first = renderSettings();
    await screen.findByText('ada@example.com');
    await failSignOut();

    await act(async () => first.unmount());
    renderSettings();

    await screen.findByText('ada@example.com');
    expect(screen.queryByText('Failed')).toBeNull();
  });
});
