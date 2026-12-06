import { useEffect } from 'react';

import { useNavigator } from '@shared/navigation';
import { useShowFailure } from '@shared/ui';
import { startAppAuthDeepLinks, useAuthLinkHost } from '@features/account';
import type { AuthIntents, LinkEvents } from '@features/account';

interface AuthDeepLinkBridgeProps {
  links: LinkEvents;
  intents: AuthIntents;
}

export function AuthDeepLinkBridge({ links, intents }: AuthDeepLinkBridgeProps): null {
  const router = useNavigator();
  const host = useAuthLinkHost();
  const showFailureAlert = useShowFailure();

  useEffect(
    () =>
      startAppAuthDeepLinks(links, router, intents, {
        host,
        showFailure: showFailureAlert,
      }),
    [links, router, intents, host, showFailureAlert],
  );
  return null;
}
