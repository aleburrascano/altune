import { ACCOUNT_PATH } from '@features/account/core/paths';
import { useWeakPasswordMark } from '@features/account/view/AccountProvider';
import { strings } from '@generated/strings';
import { useSession } from '@shared/auth';
import { Notice } from '@shared/ui';
import { Link, useLocation } from 'react-router-dom';

export function WeakPasswordNotice() {
  const { weak } = useWeakPasswordMark();
  const session = useSession();
  const location = useLocation();
  if (!weak || session.status !== 'signed-in' || location.pathname === ACCOUNT_PATH.resetPassword) {
    return null;
  }
  return (
    <Notice kind="warn">
      <strong>{strings.account.signIn.weakPassword.title}</strong>{' '}
      {strings.account.signIn.weakPassword.body}{' '}
      <Link to={ACCOUNT_PATH.resetPassword}>{strings.account.signIn.weakPassword.action}</Link>
    </Notice>
  );
}
