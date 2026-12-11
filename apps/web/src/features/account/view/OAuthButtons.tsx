import { authFailureText } from '@features/account/core/authText';
import type { Attempt } from '@features/account/view/useAction';
import { useAction } from '@features/account/view/useAction';
import { strings } from '@generated/strings';
import type { OAuthProvider } from '@shared/auth';
import { useAuthSource } from '@shared/auth';
import { useEffect } from 'react';

const GENERIC_OAUTH_TEXT = "Couldn't sign in with that provider. Please try again.";

export function OAuthButtons() {
  const source = useAuthSource();
  const { state, run, reset } = useAction<OAuthProvider, null>(
    async (provider): Promise<Attempt<null>> => {
      const reply = await source.startOAuth(provider);
      return reply.ok
        ? { ok: true, done: null }
        : { ok: false, text: authFailureText(reply.reason, GENERIC_OAUTH_TEXT) };
    },
    GENERIC_OAUTH_TEXT,
  );
  const pending = state.kind === 'pending';

  useEffect(() => {
    function restoredFromCache(event: PageTransitionEvent): void {
      if (event.persisted) reset();
    }
    window.addEventListener('pageshow', restoredFromCache);
    return () => {
      window.removeEventListener('pageshow', restoredFromCache);
    };
  }, [reset]);
  return (
    <section aria-label={strings.account.otherWays.label} className="grid gap-2">
      <p className="muted">{strings.account.divider.body}</p>
      <button
        type="button"
        className="button"
        disabled={pending}
        onClick={() => {
          run('google');
        }}
      >
        {pending ? strings.account.google.pending.status : strings.account.google.action}
      </button>
      {state.kind === 'failed' && (
        <p role="alert" className="alert">
          {state.text}
        </p>
      )}
    </section>
  );
}
