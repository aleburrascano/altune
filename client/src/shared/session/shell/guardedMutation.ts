import type {
  DefaultError,
  MutationFunctionContext,
  UseMutationOptions,
} from '@tanstack/react-query';

import type { SessionLifecycle } from '@shared/session/ports/sessionLifecycle';

export class SessionEndedError extends Error {
  constructor() {
    super('the session that started this mutation has ended');
    this.name = 'SessionEndedError';
  }
}

export function onlyWhileTheStartingSessionLasts<TData, TVariables>(
  session: SessionLifecycle,
  mutationFn: (variables: TVariables) => Promise<TData>,
) {
  return (variables: TVariables, run: MutationFunctionContext): Promise<TData> => {
    if (!session.isSameSession(session.startingSessionOf(run))) {
      return Promise.reject(new SessionEndedError());
    }
    return mutationFn(variables);
  };
}

export type SessionFenced<TContext> = TContext & { epoch: number };

type SettleResult = ReturnType<NonNullable<UseMutationOptions['onSuccess']>>;

interface GuardedMutation<TData, TVariables, TContext extends object> {
  mutationFn: (variables: TVariables) => Promise<TData>;
  onMutate?: (variables: TVariables) => TContext;
  onSuccess?: (
    data: TData,
    variables: TVariables,
    context: SessionFenced<TContext>,
  ) => SettleResult;
  onError?: (
    error: DefaultError,
    variables: TVariables,
    context: SessionFenced<TContext>,
  ) => SettleResult;
}

export function guardedMutationOptions<
  TData,
  TVariables = void,
  TContext extends object = Record<string, never>,
>(
  session: SessionLifecycle,
  { mutationFn, onMutate, onSuccess, onError }: GuardedMutation<TData, TVariables, TContext>,
): UseMutationOptions<TData, DefaultError, TVariables, SessionFenced<TContext>> {
  return {
    mutationFn: onlyWhileTheStartingSessionLasts(session, mutationFn),
    onMutate: (variables, run) => {
      const epoch = session.pinStartingSession(run);
      return Object.assign({}, onMutate?.(variables), { epoch });
    },
    ...(onSuccess ? { onSuccess: onlyInTheSameSession(session, onSuccess) } : undefined),
    ...(onError ? { onError: onlyInTheSameSession(session, onError) } : undefined),
  };
}

function onlyInTheSameSession<TSettleArg, TVariables, TContext>(
  session: SessionLifecycle,
  settle: (
    settleArg: TSettleArg,
    variables: TVariables,
    context: SessionFenced<TContext>,
  ) => SettleResult,
) {
  return (
    settleArg: TSettleArg,
    variables: TVariables,
    context: SessionFenced<TContext> | undefined,
  ) => {
    if (!context || !session.isSameSession(context.epoch)) return undefined;
    return settle(settleArg, variables, context);
  };
}
