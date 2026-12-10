import { signInFailureText } from '@features/account/core/signIn';
import { useAction } from '@features/account/view/useAction';
import type { Attempt } from '@features/account/view/useAction';
import { useAuthSource } from '@shared/auth';
import type { Credentials } from '@shared/auth';

export function useSignIn() {
  const source = useAuthSource();
  return useAction<Credentials, null>(async (credentials): Promise<Attempt<null>> => {
    const reply = await source.signInWithPassword(credentials);
    return reply.ok
      ? { ok: true, done: null }
      : { ok: false, text: signInFailureText(reply.reason) };
  }, signInFailureText('unknown'));
}
