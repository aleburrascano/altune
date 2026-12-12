import { DownloadsCard, DownloadsDock, DownloadsStrip } from '@features/download';
import { RailPlaylists } from '@features/library';
import {
  NowPlayingPanel,
  PlayerBar,
  PlayerPanelProvider,
  usePlayerPanelOpen,
} from '@features/playback';
import { strings } from '@generated/strings';
import { Outlet } from 'react-router-dom';
import { FrameNav } from '@/web/view/FrameNav';
import { StagingBanner } from '@/web/view/StagingBanner';
import { TopBar } from '@/web/view/TopBar';
import type { NavTaps } from '@/web/view/useNavTaps';
import { useNavTaps } from '@/web/view/useNavTaps';
import { useScreenViews } from '@/web/view/useScreenViews';

interface AppFrameProps {
  email: string | undefined;
}

interface ShellProps extends AppFrameProps {
  taps: NavTaps;
}

function Shell({ email, taps }: ShellProps) {
  const panelOpen = usePlayerPanelOpen();
  return (
    <div className={panelOpen ? 'shell' : 'shell panel-closed'}>
      <aside className="rail" aria-label={strings.app.frame.nav.label}>
        <div className="brand">
          <span>{strings.app.frame.brand.title}</span>
        </div>
        <FrameNav className="nav" taps={taps} />
        <RailPlaylists />
        <DownloadsCard />
      </aside>
      <div className="main">
        <TopBar email={email} />
        <main className="page">
          <Outlet />
        </main>
      </div>
      <NowPlayingPanel />
      <DownloadsStrip />
      <PlayerBar />
      <FrameNav className="tabbar" taps={taps} />
    </div>
  );
}

export function AppFrame({ email }: AppFrameProps) {
  useScreenViews();
  const taps = useNavTaps();
  return (
    <div className="app-root">
      <StagingBanner hostname={window.location.hostname} />
      <PlayerPanelProvider>
        <DownloadsDock>
          <Shell email={email} taps={taps} />
        </DownloadsDock>
      </PlayerPanelProvider>
    </div>
  );
}
