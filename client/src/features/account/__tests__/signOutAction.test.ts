import { ApiError, NetworkError } from '@shared/apiClient';
import { HTTP_SERVER_ERROR_STATUS } from '@shared/failure';

import { buildSignOutAction } from '@features/account/core/signOutAction';

function noop(): Promise<void> {
  return Promise.resolve();
}

describe('buildSignOutAction', () => {
  it('words the confirm and runs signOut only when confirmed', () => {
    const signOut = jest.fn(noop);
    const { confirm } = buildSignOutAction({ status: 'idle' }, signOut);

    expect(confirm.title).toBe('Sign out?');
    expect(confirm.body).toBe(
      'Your library stays on the server. Downloads on this device are removed.',
    );
    expect(signOut).not.toHaveBeenCalled();
    confirm.onConfirm();
    expect(signOut).toHaveBeenCalledTimes(1);
  });

  it('disables the row only while sign-out is in flight', () => {
    expect(buildSignOutAction({ status: 'loading' }, noop).row.disabled).toBe(true);
    expect(buildSignOutAction({ status: 'idle' }, noop).row.disabled).toBe(false);
  });

  it('marks only a failed sign-out row with danger copy', () => {
    for (const status of ['idle', 'loading'] as const) {
      const { row } = buildSignOutAction({ status }, noop);
      expect(row.status).toBeUndefined();
      expect(row.detail).toBeUndefined();
    }
    const failed = buildSignOutAction(
      { status: 'error', error: new NetworkError('transport', 'offline') },
      noop,
    ).row;
    expect(failed.status).toEqual({ label: 'Failed', tone: 'danger' });
    expect(failed.detail).toBe('Check your connection and try again.');
    expect(
      buildSignOutAction(
        { status: 'error', error: new ApiError(HTTP_SERVER_ERROR_STATUS, 'unavailable') },
        noop,
      ).row.detail,
    ).toBe('Something went wrong on our end. Please try again.');
  });
});
