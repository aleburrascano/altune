import type { LinkFailure, LinkKind } from '@features/account/core/authLink';
import { linkFailureText, linkIntentOf } from '@features/account/core/authLink';
import type { LinkOutcome } from '@features/account/core/linkCompleter';
import { createLinkCompleter } from '@features/account/core/linkCompleter';
import { ACCOUNT_PATH } from '@features/account/core/paths';
import { recoveryEntryAt } from '@features/account/core/recoveryWindow';
import { useAccountFlows } from '@features/account/view/AccountProvider';
import { AuthPage } from '@features/account/view/auth/Page';
import { strings } from '@generated/strings';
import { ActionLink } from '@shared/actions';
import { useAuthSource } from '@shared/auth';
import { monotonicNow, wallNow } from '@shared/timing';
import { useEffect, useRef, useState } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';

const PENDING_TEXT: Readonly<Record<LinkKind, string>> = {
  oauth: strings.account.oauthLink.status,
  confirm: strings.account.confirmLink.status,
  recovery: strings.account.recoveryLink.status,
};

interface AuthLinkScreenProps {
  kind: LinkKind;
}

export function AuthLinkScreen({ kind }: AuthLinkScreenProps) {
  const source = useAuthSource();
  const flows = useAccountFlows();
  const location = useLocation();
  const navigate = useNavigate();
  const [{ intent, parseMs }] = useState(() => {
    const parsingStartedAt = monotonicNow();
    const parsed = linkIntentOf(kind, location.search, location.hash);
    return { intent: parsed, parseMs: Math.round(monotonicNow() - parsingStartedAt) };
  });
  const [completer] = useState(() => createLinkCompleter(source));
  const [failed, setFailed] = useState<LinkFailure | null>(null);
  const opened = useRef<Promise<LinkOutcome> | null>(null);

  useEffect(() => {
    let current = true;
    window.history.replaceState(window.history.state, '', window.location.pathname);
    opened.current ??= flows.openLink({ kind, intent, completer, parseMs });
    void opened.current.then((outcome) => {
      if (!current) return;
      if (outcome !== 'landed') setFailed(outcome);
      else if (kind === 'recovery') {
        void navigate(ACCOUNT_PATH.resetPassword, {
          replace: true,
          state: recoveryEntryAt(wallNow()),
        });
      } else void navigate('/', { replace: true });
    });
    return () => {
      current = false;
    };
  }, [completer, flows, intent, kind, navigate, parseMs]);

  if (failed === null) {
    return (
      <AuthPage>
        <p role="status" aria-busy="true">
          {PENDING_TEXT[kind]}
        </p>
      </AuthPage>
    );
  }
  return (
    <AuthPage>
      <h1>{strings.account.linkFailed.title}</h1>
      <p role="alert">{linkFailureText(intent, failed)}</p>
      <ActionLink action="auth-links.failure.leave" to={ACCOUNT_PATH.signIn}>
        {strings.account.backToSignIn.action}
      </ActionLink>
    </AuthPage>
  );
}
