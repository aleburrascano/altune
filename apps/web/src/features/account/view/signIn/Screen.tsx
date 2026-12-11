import { Link } from 'react-router-dom';
import { ACCOUNT_PATH } from '@features/account/core/paths';
import { AuthPage } from '@features/account/view/auth/Page';
import { OAuthButtons } from '@features/account/view/OAuthButtons';
import { SignInForm } from '@features/account/view/signIn/Form';
import { failureTextOf } from '@features/account/view/useAction';
import { useSignIn } from '@features/account/view/signIn/useSignIn';
import { strings } from '@generated/strings';

export function SignInScreen() {
  const { state, run } = useSignIn();
  return (
    <AuthPage>
      <SignInForm
        pending={state.kind === 'pending'}
        failure={failureTextOf(state)}
        onSubmit={run}
      />
      <OAuthButtons />
      <p>
        {strings.account.signIn.prompt.body}{' '}
        <Link to={ACCOUNT_PATH.signUp}>{strings.account.signUp.action}</Link>
      </p>
    </AuthPage>
  );
}
