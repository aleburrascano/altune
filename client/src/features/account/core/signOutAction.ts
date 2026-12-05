import type { SignOutResult } from '@shared/auth';
import { describeError } from '@shared/failure';

interface SignOutRow {
  testID: string;
  label: string;
  detail?: string;
  disabled: boolean;
  status?: { label: string; tone: 'danger' };
}

interface SignOutConfirm {
  testID: string;
  title: string;
  body: string;
  confirmLabel: string;
  onConfirm: () => void;
}

export interface SignOutAction {
  key: 'sign-out';
  row: SignOutRow;
  confirm: SignOutConfirm;
}

function signOutOutcome(state: SignOutResult): Pick<SignOutRow, 'detail' | 'status'> | undefined {
  return state.status === 'error'
    ? { detail: describeError(state.error).body, status: { label: 'Failed', tone: 'danger' } }
    : undefined;
}

export function buildSignOutAction(
  state: SignOutResult,
  signOut: () => Promise<void>,
): SignOutAction {
  return {
    key: 'sign-out',
    row: {
      testID: 'settings-sign-out',
      label: 'Sign out',
      disabled: state.status === 'loading',
      ...signOutOutcome(state),
    },
    confirm: {
      testID: 'settings-confirm-sign-out',
      title: 'Sign out?',
      body: 'Your library stays on the server. Downloads on this device are removed.',
      confirmLabel: 'Sign out',
      onConfirm: () => void signOut(),
    },
  };
}
