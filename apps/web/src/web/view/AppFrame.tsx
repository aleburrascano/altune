import { SignOutButton } from '@features/account';
import { DownloadsDock } from '@features/download';
import { LIBRARY_PATH } from '@features/library';
import { PlayerBar } from '@features/playback';
import { SEARCH_PATH } from '@features/search';
import { SETTINGS_PATH } from '@features/settings';
import { NavLink, Outlet } from 'react-router-dom';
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
          <span className="text-lg">Altune</span>
          <nav aria-label="Main">
            <NavLink to={SEARCH_PATH} className="nav-link">
              Search
            </NavLink>
            <NavLink to={LIBRARY_PATH} className="nav-link">
              Library
            </NavLink>
            <NavLink to={SETTINGS_PATH} className="nav-link">
              Settings
            </NavLink>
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
