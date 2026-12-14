import type { Attempt } from '@features/account/core/attempt';
import { warn } from '@shared/log';
import { useRef, useState } from 'react';

export type ActionState<Done> =
  | { readonly kind: 'idle' }
  | { readonly kind: 'pending' }
  | { readonly kind: 'failed'; readonly text: string; readonly lines: readonly string[] }
  | { readonly kind: 'done'; readonly done: Done };

export type { Attempt };

interface ActionControl<Arg, Done> {
  state: ActionState<Done>;
  run: (arg: Arg) => void;
  reset: () => void;
}

const IDLE = { kind: 'idle' } as const;
const PENDING = { kind: 'pending' } as const;
const NO_LINES: readonly string[] = [];

export function useAction<Arg, Done>(
  attempt: (arg: Arg) => Promise<Attempt<Done>>,
  thrownText: string,
): ActionControl<Arg, Done> {
  const [state, setState] = useState<ActionState<Done>>(IDLE);
  const running = useRef(false);

  async function settle(arg: Arg): Promise<void> {
    try {
      const answer = await attempt(arg);
      setState(
        answer.ok
          ? { kind: 'done', done: answer.done }
          : { kind: 'failed', text: answer.text, lines: answer.lines ?? NO_LINES },
      );
    } catch (error) {
      warn('[account] an action threw', error);
      setState({ kind: 'failed', text: thrownText, lines: NO_LINES });
    } finally {
      running.current = false;
    }
  }

  function run(arg: Arg): void {
    if (running.current) return;
    running.current = true;
    setState(PENDING);
    void settle(arg);
  }

  function reset(): void {
    running.current = false;
    setState(IDLE);
  }

  return { state, run, reset };
}

export function failureTextOf<Done>(state: ActionState<Done>): string | null {
  return state.kind === 'failed' ? state.text : null;
}

export function failureLinesOf<Done>(state: ActionState<Done>): readonly string[] {
  return state.kind === 'failed' ? state.lines : NO_LINES;
}
