import { SignInForm } from '@features/account/view/SignInForm';
import { useSignIn } from '@features/account/view/useSignIn';

export function SignInScreen() {
  const { state, signIn } = useSignIn();
  return (
    <main className="mx-auto w-full max-w-sm p-4">
      <SignInForm
        pending={state.kind === 'pending'}
        failure={state.kind === 'failed' ? state.text : null}
        onSubmit={signIn}
      />
    </main>
  );
}
