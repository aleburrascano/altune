import { useRef, useState } from 'react';
import { signInFailureText } from '@features/account/core/signIn';
import { useAuthSource } from '@shared/auth';
import type { Credentials } from '@shared/auth';
import { warn } from '@shared/log';

type SignInState =
  | { readonly kind: 'idle' }
  | { readonly kind: 'pending' }
  | { readonly kind: 'failed'; readonly text: string };

const IDLE: SignInState = { kind: 'idle' };
const PENDING: SignInState = { kind: 'pending' };

interface SignInControl {
  state: SignInState;
  signIn: (credentials: Credentials) => void;
}

export function useSignIn(): SignInControl {
  const source = useAuthSource();
  const [state, setState] = useState<SignInState>(IDLE);
  const running = useRef(false);

  async function run(credentials: Credentials): Promise<void> {
    try {
      const reply = await source.signInWithPassword(credentials);
      setState(reply.ok ? IDLE : { kind: 'failed', text: signInFailureText(reply.reason) });
    } catch (error) {
      warn('[account] sign-in threw', error);
      setState({ kind: 'failed', text: signInFailureText('unknown') });
    } finally {
      running.current = false;
    }
  }

  function signIn(credentials: Credentials): void {
    if (running.current) return;
    running.current = true;
    setState(PENDING);
    void run(credentials);
  }

  return { state, signIn };
}
