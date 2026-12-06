import { useRef, useState } from 'react';
import { useAuthSource } from '@shared/auth';
import { warn } from '@shared/log';

type SignOutState = 'idle' | 'pending' | 'failed';

interface SignOutControl {
  state: SignOutState;
  signOut: () => void;
}

export function useSignOut(): SignOutControl {
  const source = useAuthSource();
  const [state, setState] = useState<SignOutState>('idle');
  const running = useRef(false);

  async function run(): Promise<void> {
    try {
      const reply = await source.signOut();
      if (reply.error !== null) warn('[account] sign-out was refused', reply.error);
      setState(reply.error === null ? 'idle' : 'failed');
    } catch (error) {
      warn('[account] sign-out threw', error);
      setState('failed');
    } finally {
      running.current = false;
    }
  }

  function signOut(): void {
    if (running.current) return;
    running.current = true;
    setState('pending');
    void run();
  }

  return { state, signOut };
}
