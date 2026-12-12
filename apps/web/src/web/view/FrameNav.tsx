import { LIBRARY_PATH } from '@features/library';
import { SEARCH_PATH } from '@features/search';
import { SETTINGS_PATH } from '@features/settings';
import { strings } from '@generated/strings';
import { ActionNavLink } from '@shared/actions';
import type { IconName } from '@shared/icons';
import { Icon } from '@shared/icons';
import { beginNavTapped } from '@shared/telemetry';
import type { NavTaps } from '@/web/view/useNavTaps';

interface Destination {
  readonly to: string;
  readonly icon: IconName;
  readonly title: string;
}

const DESTINATIONS: readonly Destination[] = [
  { to: SEARCH_PATH, icon: 'search', title: strings.search.screen.title },
  { to: LIBRARY_PATH, icon: 'library', title: strings.library.screen.title },
  { to: SETTINGS_PATH, icon: 'settings', title: strings.settings.screen.title },
];

interface FrameNavProps {
  className: string;
  taps: NavTaps;
}

export function FrameNav({ className, taps }: FrameNavProps) {
  return (
    <nav aria-label={strings.app.frame.sections.label} className={className}>
      {DESTINATIONS.map((destination) => (
        <ActionNavLink
          key={destination.to}
          action="app-shell.tab.select"
          to={destination.to}
          journey={{
            begin: (env) => beginNavTapped(env, { revisit: taps.revisit(destination.to) }),
            onJourney: (journey) => {
              taps.started(journey, destination.to);
            },
          }}
        >
          <Icon name={destination.icon} size={20} />
          {destination.title}
        </ActionNavLink>
      ))}
    </nav>
  );
}
