import { useSessionExpired, useSession } from '@shared/auth';
import { userIdOrNull } from '@shared/catalog';
import { AppRedirect, useRouteSegments } from '@shared/navigation';
import { Text, Wordmark } from '@shared/ui';
import { useRecoveryUnlocked } from '@features/account/view/useRecoveryUnlocked';
import { RESET_PASSWORD_ROUTE_SEGMENT } from '@features/account/core/authIntent';
import { useRecoveryUnlock } from '@features/account/view/signIn/Provider';

import {
  AuthFullScreenNotice,
  InvalidRecoveryLinkNotice,
  SessionExpiredNotice,
} from '@features/account/view/auth/Notices';

interface AuthGateProps {
  children: React.ReactNode;
}

export function AuthGate({ children }: AuthGateProps) {
  const session = useSession();
  const recovery = useRecoveryUnlock();
  const sessionExpired = useSessionExpired();
  const signedInUserId = userIdOrNull(
    session.status === 'signed-in' ? session.session.user.id : null,
  );
  const recoveryUnlocked = useRecoveryUnlocked(recovery, signedInUserId);
  const segments = useRouteSegments();
  const inAuthGroup = segments[0] === '(auth)';
  const onRecoveryRoute = inAuthGroup && segments[1] === RESET_PASSWORD_ROUTE_SEGMENT;
  const onAuthCallbackRoute = segments[0] === 'auth';

  if (session.status === 'loading') {
    return <AuthSplash />;
  }

  if (onRecoveryRoute) {
    return recoveryUnlocked ? <>{children}</> : <InvalidRecoveryLinkNotice />;
  }

  if (session.status === 'signed-out' && !inAuthGroup && !onAuthCallbackRoute) {
    return <AppRedirect href="/sign-in" />;
  }

  if (session.status === 'signed-in' && sessionExpired && !inAuthGroup) {
    return <SessionExpiredNotice />;
  }

  if (session.status === 'signed-in' && inAuthGroup) {
    return <AppRedirect href="/library" />;
  }

  return <>{children}</>;
}

function AuthSplash() {
  return (
    <AuthFullScreenNotice testID="auth-splash">
      <Wordmark size={44} />
      <Text variant="label" tone="tertiary">
        Loading…
      </Text>
    </AuthFullScreenNotice>
  );
}
