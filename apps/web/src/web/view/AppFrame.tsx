import { SignOutButton } from '@features/account';
import { DownloadsDock } from '@features/download';
import { LIBRARY_PATH } from '@features/library';
import { PlayerBar } from '@features/playback';
import { SEARCH_PATH } from '@features/search';
import { SETTINGS_PATH } from '@features/settings';
import { strings } from '@generated/strings';
import { ActionNavLink } from '@shared/actions';
import { beginNavTapped } from '@shared/telemetry';
import { Outlet } from 'react-router-dom';
import { StagingBanner } from '@/web/view/StagingBanner';
import { useNavTaps } from '@/web/view/useNavTaps';
import { useScreenViews } from '@/web/view/useScreenViews';

interface AppFrameProps {
  email: string | undefined;
}

const TABS = [
  { path: SEARCH_PATH, title: strings.search.screen.title },
  { path: LIBRARY_PATH, title: strings.library.screen.title },
  { path: SETTINGS_PATH, title: strings.settings.screen.title },
] as const;

export function AppFrame({ email }: AppFrameProps) {
  useScreenViews();
  const taps = useNavTaps();
  return (
    <>
      <StagingBanner hostname={window.location.hostname} />
      <header className="frame-header flex flex-wrap items-center justify-between gap-2 p-4">
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-lg">{strings.app.frame.brand.title}</span>
          <nav aria-label={strings.app.frame.nav.label}>
            {TABS.map((tab) => (
              <ActionNavLink
                key={tab.path}
                action="app-shell.tab.select"
                to={tab.path}
                className="nav-link"
                journey={{
                  begin: (env) => beginNavTapped(env, { revisit: taps.revisit(tab.path) }),
                  onJourney: (journey) => {
                    taps.started(journey, tab.path);
                  },
                }}
              >
                {tab.title}
              </ActionNavLink>
            ))}
          </nav>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {email !== undefined && <span className="muted">{email}</span>}
          <SignOutButton />
        </div>
      </header>
      <main className="mx-auto w-full max-w-3xl p-4">
        <Outlet />
      </main>
      <div className="activity-dock">
        <DownloadsDock />
        <PlayerBar />
      </div>
    </>
  );
}
