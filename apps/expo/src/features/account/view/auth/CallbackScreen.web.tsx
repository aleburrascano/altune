import { useEffect, useState, type ReactElement } from 'react';

import { warn } from '@shared/log';
import { NetworkError } from '@shared/failure';
import { useNavigator } from '@shared/navigation';
import { Text } from '@shared/ui';

import type { AuthIntentResult } from '@features/account/core/authIntent';
import type { AuthIntents, AuthRouter } from '@features/account/ports/ports';
import { useAuthIntents } from '@features/account/view/signIn/Provider';
import { useAuthLinkHost } from '@features/account/view/auth/useLinkHost';
import type { AuthLinkHost } from '@features/account/core/authRedirect';
import { thrownErrorDetail } from '@features/account/core/errors';
import { type AuthLinkIntent, parseAuthLink } from '@features/account/core/parseAuthLink';

import { AuthFullScreenNotice } from '@features/account/view/auth/Notices';
import { BackToSignInLink } from '@features/account/view/BackToSignInLink';

type FailureState = 'refused' | 'unreachable';
type Failure = (state: FailureState) => void;
type ScreenState = 'pending' | FailureState;

function stripCredentialsFromUrl(): void {
  window.history.replaceState(null, '', window.location.pathname);
}

function landingRouteFor(kind: AuthLinkIntent['kind']): '/library' | null {
  return kind === 'oauth' || kind === 'confirm' ? '/library' : null;
}

function landed(outcome: AuthIntentResult): boolean {
  return outcome.kind === 'success' || outcome.kind === 'deduped';
}

function navigateToLanding(intent: AuthLinkIntent, router: AuthRouter): 'ok' {
  const route = landingRouteFor(intent.kind);
  if (route) router.replace(route);
  return 'ok';
}

function reportRefusal(kind: AuthLinkIntent['kind'], outcome: AuthIntentResult): void {
  if (outcome.kind !== 'failure') return;
  warn('[auth] web callback exchange failed', {
    intent: kind,
    cause: outcome.cause,
    error: outcome.error,
  });
}

async function exchangeUrl(
  intents: AuthIntents,
  url: string,
  router: AuthRouter,
  host: AuthLinkHost,
): Promise<'ok' | 'refused'> {
  const intent = parseAuthLink(url, host);
  const outcome = await intents.complete(intent, router);
  if (landed(outcome)) return navigateToLanding(intent, router);
  reportRefusal(intent.kind, outcome);
  return 'refused';
}

async function completeCallback(
  intents: AuthIntents,
  router: AuthRouter,
  host: AuthLinkHost,
): Promise<'ok' | 'refused'> {
  const url = window.location.href;
  stripCredentialsFromUrl();
  return exchangeUrl(intents, url, router, host);
}

function failureStateFor(err: unknown): FailureState {
  return err instanceof NetworkError ? 'unreachable' : 'refused';
}

function reportThrown(err: unknown): void {
  warn('[auth] web callback exchange threw', thrownErrorDetail(err));
}

function onMountCompleteCallback(
  intents: AuthIntents,
  router: AuthRouter,
  host: AuthLinkHost,
  onFailure: Failure,
): () => void {
  let active = true;
  function fail(state: FailureState): void {
    if (active) onFailure(state);
  }
  completeCallback(intents, router, host)
    .then((outcome) => (outcome === 'refused' ? fail('refused') : undefined))
    .catch((err: unknown) => (reportThrown(err), fail(failureStateFor(err))));
  return () => {
    active = false;
  };
}

function useAuthCallbackState(router: AuthRouter): ScreenState {
  const intents = useAuthIntents();
  const host = useAuthLinkHost();
  const [state, setState] = useState<ScreenState>('pending');
  useEffect(
    () => onMountCompleteCallback(intents, router, host, setState),
    [intents, router, host],
  );
  return state;
}

function AuthCallbackPending(): ReactElement {
  return (
    <AuthFullScreenNotice testID="auth-callback-pending">
      <Text variant="label" tone="tertiary">
        Signing you in…
      </Text>
    </AuthFullScreenNotice>
  );
}

function AuthCallbackErrorHeading(): ReactElement {
  return (
    <Text variant="displayL" style={{ textAlign: 'center' }}>
      This link didn&apos;t work
    </Text>
  );
}

const ERROR_COPY: Record<FailureState, string> = {
  refused: 'It may have expired or already been used. Request a new one from the sign-in screen.',
  unreachable: 'We could not reach the server. Check your connection and open the link again.',
};

interface AuthCallbackErrorProps {
  state: FailureState;
}

function AuthCallbackErrorBody({ state }: AuthCallbackErrorProps): ReactElement {
  return (
    <Text variant="body" tone="secondary" style={{ textAlign: 'center' }}>
      {ERROR_COPY[state]}
    </Text>
  );
}

function AuthCallbackError({ state }: AuthCallbackErrorProps): ReactElement {
  return (
    <AuthFullScreenNotice testID="auth-callback-error" padded>
      <AuthCallbackErrorHeading />
      <AuthCallbackErrorBody state={state} />
      <BackToSignInLink testID="auth-callback-signin" />
    </AuthFullScreenNotice>
  );
}

export function AuthCallbackScreen(): ReactElement {
  const router = useNavigator();
  const state = useAuthCallbackState(router);
  return state === 'pending' ? <AuthCallbackPending /> : <AuthCallbackError state={state} />;
}
