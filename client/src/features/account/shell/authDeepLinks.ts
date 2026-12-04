import { warn } from '@shared/log';
import type { ShowFailureAlert } from '@shared/ui';
import type { AuthIntentResult } from '@features/account/core/authIntent';
import type { AuthLinkHost } from '@features/account/core/authRedirect';
import { thrownErrorDetail } from '@features/account/core/errors';
import { type AuthLinkIntent, parseAuthLink } from '@features/account/core/parseAuthLink';
import type { AuthIntents, AuthRouter, LinkEvents } from '@features/account/ports/ports';
import { isPresent } from '@features/account/core/isPresent';

type LinkKind = AuthLinkIntent['kind'];

export interface DeepLinkDeps {
  host: AuthLinkHost;
  showFailure: ShowFailureAlert;
}

function reportRefusedLink(
  kind: LinkKind,
  outcome: AuthIntentResult,
  showFailure: ShowFailureAlert,
): void {
  if (outcome.kind !== 'failure') {
    return;
  }
  warn('[auth] deep link exchange failed', {
    intent: kind,
    cause: outcome.cause,
    error: outcome.error,
  });
  showFailure({
    surface: 'auth.deep_link.refused',
    title: "This link didn't work",
    message: 'It may have expired or already been used. Request a new one from the sign-in screen.',
  });
}

async function reportFailedExchange(
  kind: LinkKind,
  exchange: Promise<AuthIntentResult>,
  showFailure: ShowFailureAlert,
): Promise<void> {
  try {
    reportRefusedLink(kind, await exchange, showFailure);
  } catch (err) {
    warn('[auth] deep link exchange threw', { intent: kind, ...thrownErrorDetail(err) });
    showFailure({
      surface: 'auth.deep_link.threw',
      title: "Couldn't open that link",
      message: 'Check your connection and try opening the link again.',
    });
  }
}

export function startAppAuthDeepLinks(
  links: LinkEvents,
  router: AuthRouter,
  intents: AuthIntents,
  { host, showFailure }: DeepLinkDeps,
): () => void {
  let active = true;

  const handle = (url: string | null): void => {
    if (!isPresent(url) || !active) {
      return;
    }
    const intent = parseAuthLink(url, host);
    void reportFailedExchange(intent.kind, intents.complete(intent, router), showFailure);
  };

  links
    .initialUrl()
    .then(handle)
    .catch((err: unknown) => {
      warn('[auth] initial url read failed', thrownErrorDetail(err));
    });
  const unsubscribe = links.subscribeUrl(handle);

  return () => {
    active = false;
    unsubscribe();
  };
}
