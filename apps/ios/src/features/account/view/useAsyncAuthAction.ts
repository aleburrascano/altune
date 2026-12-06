import { useRef, useState } from 'react';

import { warn } from '@shared/log';
import { isNetworkError } from '@shared/failure';

import { withAuthDeadline } from '@shared/auth';
import { thrownErrorDetail } from '@features/account/core/errors';

function reportUnrecognizedFailure(err: unknown): void {
  warn('[auth] an auth action failed for an unrecognized reason', thrownErrorDetail(err));
}

interface ThrownAuthFailure {
  kind: 'error';
  reason: 'network' | 'unknown';
}

type AuthActionState<O> = { kind: 'idle' } | { kind: 'pending' } | ThrownAuthFailure | O;

interface AsyncAuthAction<O, A extends unknown[]> {
  state: AuthActionState<O>;
  run: (...args: A) => Promise<void>;
}

interface InFlightRef {
  current: boolean;
}

async function releaseWhenSettled(
  body: (started: (work: Promise<unknown>) => void) => Promise<void>,
  inFlight: InFlightRef,
): Promise<void> {
  let started: Promise<unknown> = Promise.resolve();
  try {
    await body((work) => {
      started = work;
    });
  } finally {
    function release(): void {
      inFlight.current = false;
    }
    started.then(release, release);
  }
}

export function useAsyncAuthAction<O extends { kind: string }, A extends unknown[]>(
  attempt: (...args: A) => Promise<O>,
): AsyncAuthAction<O, A> {
  const [state, setState] = useState<AuthActionState<O>>({ kind: 'idle' });
  const inFlight = useRef(false);

  async function run(...args: A): Promise<void> {
    if (inFlight.current) return;
    inFlight.current = true;
    setState({ kind: 'pending' });
    await releaseWhenSettled(async (started) => {
      try {
        const work = attempt(...args);
        started(work);
        setState(await withAuthDeadline(work));
      } catch (err) {
        const reason = isNetworkError(err) ? 'network' : 'unknown';
        if (reason === 'unknown') {
          reportUnrecognizedFailure(err);
        }
        const failure: ThrownAuthFailure = { kind: 'error', reason };
        setState(failure);
      }
    }, inFlight);
  }

  return { state, run };
}
