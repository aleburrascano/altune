import type { LinkFailure, LinkKind } from '@features/account/core/authLink';
import { linkFailureText, linkIntentOf } from '@features/account/core/authLink';
import type { LinkOutcome } from '@features/account/core/linkCompleter';
import { createLinkCompleter } from '@features/account/core/linkCompleter';
import { ACCOUNT_PATH } from '@features/account/core/paths';
import { recoveryEntryAt } from '@features/account/core/recoveryWindow';
import { useAccountFlows } from '@features/account/view/AccountProvider';
import { AuthDone } from '@features/account/view/auth/Done';
import { AuthPage } from '@features/account/view/auth/Page';
import { strings } from '@generated/strings';
import { ActionLink } from '@shared/actions';
import { useAuthSource } from '@shared/auth';
import { Icon } from '@shared/icons';
import { monotonicNow, wallNow } from '@shared/timing';
import { useEffect, useRef, useState } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';

const SPINNER_PX = 16;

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
        <p role="status" aria-busy="true" className="loading">
          <span className="spin">
            <Icon name="retry" size={SPINNER_PX} />
          </span>
          {PENDING_TEXT[kind]}
        </p>
      </AuthPage>
    );
  }
  return (
    <AuthPage>
      <AuthDone tone="bad" icon="errorCircle" title={strings.account.linkFailed.title}>
        <p role="alert" className="muted">
          {linkFailureText(intent, failed)}
        </p>
      </AuthDone>
      <ActionLink
        action="auth-links.failure.leave"
        to={ACCOUNT_PATH.signIn}
        className="btn btn-primary"
      >
        {strings.account.backToSignIn.action}
      </ActionLink>
    </AuthPage>
  );
}
