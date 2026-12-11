import { SignOutButton } from '@features/account';
import { DownloadsDock } from '@features/download';
import { LIBRARY_PATH } from '@features/library';
import { PlayerBar } from '@features/playback';
import { SEARCH_PATH } from '@features/search';
import { SETTINGS_PATH } from '@features/settings';
import { strings } from '@generated/strings';
import { ActionNavLink } from '@shared/actions';
import { Outlet } from 'react-router-dom';
import { StagingBanner } from '@/web/view/StagingBanner';
import { useScreenViews } from '@/web/view/useScreenViews';

interface AppFrameProps {
  email: string | undefined;
}

export function AppFrame({ email }: AppFrameProps) {
  useScreenViews();
  return (
    <>
      <StagingBanner hostname={window.location.hostname} />
      <header className="frame-header flex flex-wrap items-center justify-between gap-2 p-4">
        <div className="flex flex-wrap items-center gap-2">
          <span className="text-lg">{strings.app.frame.brand.title}</span>
          <nav aria-label={strings.app.frame.nav.label}>
            <ActionNavLink action="app-shell.tab.select" to={SEARCH_PATH} className="nav-link">
              {strings.search.screen.title}
            </ActionNavLink>
            <ActionNavLink action="app-shell.tab.select" to={LIBRARY_PATH} className="nav-link">
              {strings.library.screen.title}
            </ActionNavLink>
            <ActionNavLink action="app-shell.tab.select" to={SETTINGS_PATH} className="nav-link">
              {strings.settings.screen.title}
            </ActionNavLink>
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
