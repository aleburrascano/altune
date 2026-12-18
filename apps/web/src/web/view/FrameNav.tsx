import { LIBRARY_PATH } from '@features/library';
import { FAVORITES_PATH } from '@features/search';
import { SETTINGS_PATH } from '@features/settings';
import { strings } from '@generated/strings';
import type { IconName } from '@shared/icons';
import { Icon } from '@shared/icons';
import { SEARCH_PATH } from '@shared/routes';
import { TabLink } from '@/web/view/TabLink';
import type { NavTaps } from '@/web/view/useNavTaps';

interface Destination {
  readonly to: string;
  readonly icon: IconName;
  readonly title: string;
}

const DESTINATIONS: readonly Destination[] = [
  { to: SEARCH_PATH, icon: 'search', title: strings.search.screen.title },
  { to: LIBRARY_PATH, icon: 'library', title: strings.library.screen.title },
  { to: FAVORITES_PATH, icon: 'favorite', title: strings.favorites.screen.title },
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
        <TabLink key={destination.to} to={destination.to} taps={taps}>
          <Icon name={destination.icon} size={20} />
          {destination.title}
        </TabLink>
      ))}
    </nav>
  );
}
