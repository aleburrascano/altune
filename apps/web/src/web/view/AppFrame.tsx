import { WeakPasswordNotice } from '@features/account';
import { DownloadsCard, DownloadsDock, DownloadsStrip } from '@features/download';
import { RailPlaylists } from '@features/library';
import type { MediaSource } from '@features/playback';
import {
  NowPlayingPanel,
  PlayerBar,
  PlayerOptionsDialog,
  PlayerPanelProvider,
  usePanelCover,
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
  media?: MediaSource | undefined;
}

interface ShellProps {
  email: string | undefined;
  taps: NavTaps;
}

interface InertProps {
  readonly inert: '' | undefined;
}

const INERT: InertProps = { inert: '' };
const ACTIVE: InertProps = { inert: undefined };

function Shell({ email, taps }: ShellProps) {
  const panelOpen = usePlayerPanelOpen();
  const cover = usePanelCover();
  const covered = cover === 'none' ? ACTIVE : INERT;
  const barCovered = cover === 'full' ? INERT : ACTIVE;
  return (
    <div className={panelOpen ? 'shell' : 'shell panel-closed'}>
      <aside className="rail" aria-label={strings.app.frame.nav.label} {...covered}>
        <div className="brand">
          <span>{strings.app.frame.brand.title}</span>
        </div>
        <FrameNav className="nav" taps={taps} />
        <RailPlaylists />
        <DownloadsCard />
      </aside>
      <div className="main" {...covered}>
        <TopBar email={email} taps={taps} />
        <main className="page">
          <Outlet />
        </main>
      </div>
      <NowPlayingPanel />
      <div className="contents" {...covered}>
        <DownloadsStrip />
      </div>
      <div className="contents" {...barCovered}>
        <PlayerBar />
      </div>
      <div className="contents" {...covered}>
        <FrameNav className="tabbar" taps={taps} />
      </div>
      <PlayerOptionsDialog />
    </div>
  );
}

export function AppFrame({ email, media }: AppFrameProps) {
  useScreenViews();
  const taps = useNavTaps();
  return (
    <div className="app-root">
      <StagingBanner hostname={window.location.hostname} />
      <WeakPasswordNotice />
      <PlayerPanelProvider media={media}>
        <DownloadsDock>
          <Shell email={email} taps={taps} />
        </DownloadsDock>
      </PlayerPanelProvider>
    </div>
  );
}
