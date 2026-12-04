import {
  isCancelledError,
  MutationCache,
  QueryCache,
  useMutation,
  useQueryClient,
  type MutationFunctionContext,
  type QueryClient,
  type QueryKey,
  type UseMutationOptions,
  type UseMutationResult,
} from '@tanstack/react-query';

import { correlationIdOf, httpStatusOf } from '@shared/failure';
import {
  onlyWhileTheStartingSessionLasts,
  SessionEndedError,
  useSessionLifecycle,
  type SessionLifecycle,
} from '@shared/session';
import type { TrackId } from '@shared/catalog';
import { useTelemetry, type Telemetry, type UserActionPayload } from '@shared/telemetry';
import { useShowFailure, type ShowFailureAlert } from '@shared/ui';

export type AppMutationOptions<TData, TError extends Error, TVars, TCtx> = UseMutationOptions<
  TData,
  TError,
  TVars,
  TCtx
> & {
  action: string;
  trackIdOf?: (vars: TVars) => TrackId | undefined;
};

function isExpectedFailure(error: unknown): boolean {
  return isCancelledError(error) || error instanceof SessionEndedError;
}

function failureFields(failure: Error): Partial<UserActionPayload> {
  const status = httpStatusOf(failure);
  const correlationId = correlationIdOf(failure);
  return Object.assign(
    { error: failure.message },
    status === undefined ? undefined : { status },
    correlationId === undefined ? undefined : { correlation_id: correlationId },
  );
}

type RecordUserAction = Telemetry['recordUserAction'];

function recordOutcome(
  recordUserAction: RecordUserAction,
  action: string,
  trackId: TrackId | undefined,
  failure?: Error,
): void {
  if (failure instanceof SessionEndedError) return;
  recordUserAction(
    Object.assign(
      { action, outcome: failure ? 'failed' : 'succeeded' },
      trackId === undefined ? undefined : { track_id: trackId },
      failure ? failureFields(failure) : undefined,
    ),
  );
}

type TrackIdOf<TVars> = ((vars: TVars) => TrackId | undefined) | undefined;

function recordingOnSuccess<TData, TError extends Error, TVars, TCtx>(
  recordUserAction: RecordUserAction,
  action: string,
  trackIdOf: TrackIdOf<TVars>,
  inner: UseMutationOptions<TData, TError, TVars, TCtx>['onSuccess'],
): NonNullable<UseMutationOptions<TData, TError, TVars, TCtx>['onSuccess']> {
  return (data, vars, ctx, run) => {
    recordOutcome(recordUserAction, action, trackIdOf?.(vars));
    return inner?.(data, vars, ctx, run);
  };
}

function recordingOnError<TData, TError extends Error, TVars, TCtx>(
  recordUserAction: RecordUserAction,
  action: string,
  trackIdOf: TrackIdOf<TVars>,
  inner: UseMutationOptions<TData, TError, TVars, TCtx>['onError'],
): NonNullable<UseMutationOptions<TData, TError, TVars, TCtx>['onError']> {
  return (error, vars, ctx, run) => {
    recordOutcome(recordUserAction, action, trackIdOf?.(vars), error);
    return inner?.(error, vars, ctx, run);
  };
}

function recordingHandlers<TData, TError extends Error, TVars, TCtx>(
  recordUserAction: RecordUserAction,
  action: string,
  trackIdOf: TrackIdOf<TVars>,
  options: UseMutationOptions<TData, TError, TVars, TCtx>,
): UseMutationOptions<TData, TError, TVars, TCtx> {
  return {
    onSuccess: recordingOnSuccess(recordUserAction, action, trackIdOf, options.onSuccess),
    onError: recordingOnError(recordUserAction, action, trackIdOf, options.onError),
  };
}

export function useAppMutation<TData, TError extends Error, TVars, TCtx>(
  options: AppMutationOptions<TData, TError, TVars, TCtx>,
): UseMutationResult<TData, TError, TVars, TCtx> {
  const { action, trackIdOf, ...rest } = options;
  const { recordUserAction } = useTelemetry();
  return useMutation<TData, TError, TVars, TCtx>({
    ...rest,
    ...recordingHandlers(recordUserAction, action, trackIdOf, rest),
  });
}

type ReportClientError = Telemetry['reportClientError'];

export function appQueryCache(reportClientError: ReportClientError): QueryCache {
  return new QueryCache({
    onError: (error) => {
      if (isExpectedFailure(error)) return;
      reportClientError(error, 'query');
    },
  });
}

export function appMutationCache(reportClientError: ReportClientError): MutationCache {
  return new MutationCache({
    onError: (error) => {
      if (isExpectedFailure(error)) return;
      reportClientError(error, 'mutation');
    },
  });
}

const NO_KEYS: readonly QueryKey[] = [];

interface ErrorAlert {
  title: string;
  message: string;
}

interface BaseOptions<TData, TVariables> {
  action: string;
  queryKey: QueryKey;
  mutationFn: (variables: TVariables) => Promise<TData>;
  invalidate?: (variables: TVariables) => readonly QueryKey[];
  alertOnError?: (variables: TVariables, error: Error) => ErrorAlert;
  onSuccess?: (data: TData, variables: TVariables) => void;
}

export type OptimisticMutationOptions<TData, TVariables, TCache> = BaseOptions<
  TData,
  TVariables
> & {
  applyOptimistic: (previous: TCache, variables: TVariables) => TCache;
  revertOptimistic: (current: TCache, variables: TVariables, previous: TCache) => TCache;
};

interface Snapshot<TCache> {
  previous: TCache | undefined;
  epoch: number;
}

type SuccessCallback<TData, TVariables, TCache> = (
  settled: TData,
  variables: TVariables,
  snapshot: Snapshot<TCache> | undefined,
  run: MutationFunctionContext,
) => void;

function takenInThisSession<TCache>(
  session: SessionLifecycle,
  snapshot: Snapshot<TCache> | undefined,
): snapshot is Snapshot<TCache> {
  return session.isSameSession(snapshot?.epoch);
}

function onlyInTheStartingSession<TData, TVariables, TCache>(
  session: SessionLifecycle,
  onSuccess: SuccessCallback<TData, TVariables, TCache>,
): SuccessCallback<TData, TVariables, TCache> {
  return (settled, variables, snapshot, run) => {
    if (takenInThisSession(session, snapshot)) onSuccess(settled, variables, snapshot, run);
  };
}

function alertAfterRollback<TVariables>(
  showFailure: ShowFailureAlert,
  action: string,
  alertOnError: ((variables: TVariables, error: Error) => ErrorAlert) | undefined,
  variables: TVariables,
  error: Error,
): void {
  if (!alertOnError) return;
  const { title, message } = alertOnError(variables, error);
  showFailure({ surface: action, title, message });
}

export function refetchWithoutEvent(queryClient: QueryClient, keys: readonly QueryKey[]): void {
  for (const queryKey of keys) void queryClient.invalidateQueries({ queryKey });
}

export function useOptimisticMutation<TData, TVariables, TCache>(
  options: OptimisticMutationOptions<TData, TVariables, TCache>,
) {
  const queryClient = useQueryClient();
  const session = useSessionLifecycle();
  const showFailure = useShowFailure();
  const { queryKey, alertOnError } = options;
  function keysNoEventCovers(variables: TVariables): readonly QueryKey[] {
    return options.invalidate?.(variables) ?? NO_KEYS;
  }

  const writeOptimistic = (previous: TCache | undefined, variables: TVariables): void => {
    if (previous !== undefined) {
      queryClient.setQueryData(queryKey, options.applyOptimistic(previous, variables));
    }
  };

  const optimisticWrite = (variables: TVariables, epoch: number): Snapshot<TCache> => {
    const previous = queryClient.getQueryData<TCache>(queryKey);
    if (session.isSameSession(epoch)) writeOptimistic(previous, variables);
    return { previous, epoch };
  };

  function rollback(variables: TVariables, { previous }: Snapshot<TCache>): void {
    if (previous === undefined) return;
    queryClient.setQueryData<TCache>(queryKey, (current) =>
      current !== undefined ? options.revertOptimistic(current, variables, previous) : current,
    );
  }

  return useAppMutation<TData, Error, TVariables, Snapshot<TCache>>({
    action: options.action,
    mutationFn: onlyWhileTheStartingSessionLasts(session, options.mutationFn),
    onMutate: async (variables, run) => {
      const epoch = session.pinStartingSession(run);
      await queryClient.cancelQueries({ queryKey });
      return optimisticWrite(variables, epoch);
    },
    ...(options.onSuccess
      ? { onSuccess: onlyInTheStartingSession(session, options.onSuccess) }
      : undefined),
    onError: (error, variables, context) => {
      if (!takenInThisSession(session, context)) return;
      rollback(variables, context);
      alertAfterRollback(showFailure, options.action, alertOnError, variables, error);
    },
    onSettled: (_data, _error, variables, context) => {
      if (!takenInThisSession(session, context)) return undefined;
      return Promise.all(
        keysNoEventCovers(variables).map((key) => queryClient.invalidateQueries({ queryKey: key })),
      );
    },
  });
}
