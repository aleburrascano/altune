import { useEffect, useState } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { linkIntentOf } from '@features/account/core/authLink';
import type { LinkKind } from '@features/account/core/authLink';
import { ACCOUNT_PATH, RECOVERY_ENTRY } from '@features/account/core/paths';
import { createLinkCompleter } from '@features/account/core/linkCompleter';
import { AuthPage } from '@features/account/view/AuthPage';
import { useAuthSource } from '@shared/auth';

type Failed = 'refused' | 'unreachable';

const PENDING_TEXT: Readonly<Record<LinkKind, string>> = {
  oauth: 'Signing you in…',
  confirm: 'Confirming your email…',
  recovery: 'Checking your reset link…',
};

const FAILED_TEXT: Readonly<Record<Failed, string>> = {
  refused: 'It may have expired or already been used. Request a new one from the sign-in screen.',
  unreachable: 'We could not reach the server. Check your connection and open the link again.',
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
  const [failed, setFailed] = useState<Failed | null>(null);

  useEffect(() => {
    let current = true;
    window.history.replaceState(window.history.state, '', window.location.pathname);
    void completer.complete(intent).then((outcome) => {
      if (!current) return;
      if (outcome !== 'landed') setFailed(outcome);
      else if (kind === 'recovery') {
        void navigate(ACCOUNT_PATH.resetPassword, { replace: true, state: RECOVERY_ENTRY });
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
      <h1>This link didn&apos;t work</h1>
      <p role="alert">{FAILED_TEXT[failed]}</p>
      <Link to={ACCOUNT_PATH.signIn}>Back to sign in</Link>
    </AuthPage>
  );
}
