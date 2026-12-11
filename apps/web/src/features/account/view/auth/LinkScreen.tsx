import type { LinkFailure, LinkKind } from '@features/account/core/authLink';
import { linkFailureText, linkIntentOf } from '@features/account/core/authLink';
import { createLinkCompleter } from '@features/account/core/linkCompleter';
import { ACCOUNT_PATH } from '@features/account/core/paths';
import { recoveryEntryAt } from '@features/account/core/recoveryWindow';
import { AuthPage } from '@features/account/view/auth/Page';
import { strings } from '@generated/strings';
import { useAuthSource } from '@shared/auth';
import { wallNow } from '@shared/timing';
import { useEffect, useState } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';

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
  const location = useLocation();
  const navigate = useNavigate();
  const [intent] = useState(() => linkIntentOf(kind, location.search, location.hash));
  const [completer] = useState(() => createLinkCompleter(source));
  const [failed, setFailed] = useState<LinkFailure | null>(null);

  useEffect(() => {
    let current = true;
    window.history.replaceState(window.history.state, '', window.location.pathname);
    void completer.complete(intent).then((outcome) => {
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
  }, [completer, intent, kind, navigate]);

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
      <Link to={ACCOUNT_PATH.signIn}>{strings.account.backToSignIn.action}</Link>
    </AuthPage>
  );
}
