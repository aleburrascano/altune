import { useAccountFlows } from '@features/account/view/AccountProvider';
import { warn } from '@shared/log';
import { useRef, useState } from 'react';

type SignOutState = 'idle' | 'pending' | 'failed';

interface SignOutControl {
  state: SignOutState;
  signOut: () => void;
}

export function useSignOut(): SignOutControl {
  const flows = useAccountFlows();
  const [state, setState] = useState<SignOutState>('idle');
  const running = useRef(false);

  async function run(): Promise<void> {
    try {
      const done = await flows.signOut(flows.beginSignOut());
      setState(done ? 'idle' : 'failed');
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
