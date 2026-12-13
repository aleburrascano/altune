import { ActionNavLink } from '@shared/actions';
import { beginNavTapped } from '@shared/telemetry';
import type { ReactNode } from 'react';
import type { NavTaps } from '@/web/view/useNavTaps';

interface TabLinkProps {
  to: string;
  taps: NavTaps;
  children: ReactNode;
}

export function TabLink({ to, taps, children }: TabLinkProps) {
  return (
    <ActionNavLink
      action="app-shell.tab.select"
      to={to}
      journey={{
        begin: (env) => beginNavTapped(env, { revisit: taps.revisit(to) }),
        onJourney: (journey) => {
          taps.started(journey, to);
        },
      }}
    >
      {children}
    </ActionNavLink>
  );
}
