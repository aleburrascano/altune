import { SignOutPrompt } from '@features/account/view/signOut/Prompt';
import { useSignOut } from '@features/account/view/signOut/useSignOut';

interface SignOutButtonProps {
  onConfirmed?: (() => void) | undefined;
}

export function SignOutButton({ onConfirmed }: SignOutButtonProps) {
  const { state, signOut } = useSignOut();
  return (
    <SignOutPrompt
      pending={state === 'pending'}
      failed={state === 'failed'}
      onConfirm={() => {
        if (state === 'pending') return;
        onConfirmed?.();
        signOut();
      }}
    />
  );
}
