import { SignOutPrompt } from '@features/account/view/SignOutPrompt';
import { useSignOut } from '@features/account/view/useSignOut';

export function SignOutButton() {
  const { state, signOut } = useSignOut();
  return (
    <SignOutPrompt pending={state === 'pending'} failed={state === 'failed'} onConfirm={signOut} />
  );
}
