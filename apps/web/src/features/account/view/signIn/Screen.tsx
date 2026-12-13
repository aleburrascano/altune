import { ACCOUNT_PATH } from '@features/account/core/paths';
import { AuthPage } from '@features/account/view/auth/Page';
import { OAuthButtons } from '@features/account/view/OAuthButtons';
import { SignInForm } from '@features/account/view/signIn/Form';
import { useSignIn } from '@features/account/view/signIn/useSignIn';
import { failureTextOf } from '@features/account/view/useAction';
import { strings } from '@generated/strings';
import { ActionLink } from '@shared/actions';

export function SignInScreen() {
  const { state, run } = useSignIn();
  return (
    <AuthPage>
      <SignInForm
        pending={state.kind === 'pending'}
        failure={failureTextOf(state)}
        onSubmit={run}
      />
      <OAuthButtons action="sign-in.google.start" />
      <p className="auth-switch">
        {strings.account.signIn.prompt.body}{' '}
        <ActionLink action="sign-in.sign-up.open" to={ACCOUNT_PATH.signUp}>
          {strings.account.signUp.action}
        </ActionLink>
      </p>
    </AuthPage>
  );
}
