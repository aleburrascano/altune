import { SignOutPrompt } from '@features/account/view/signOut/Prompt';
import { useSignOut } from '@features/account/view/signOut/useSignOut';

export function SignOutButton() {
  const { state, signOut } = useSignOut();
  return (
    <SignOutPrompt pending={state === 'pending'} failed={state === 'failed'} onConfirm={signOut} />
  );
}
