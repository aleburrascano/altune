import { FrameSearch } from '@features/search';
import { SEARCH_PATH } from '@shared/routes';
import { useLocation } from 'react-router-dom';
import { AccountMenu } from '@/web/view/AccountMenu';
import type { NavTaps } from '@/web/view/useNavTaps';

interface TopBarProps {
  email: string | undefined;
  taps: NavTaps;
}

const HOME_PATH = '/';

function hasOwnSearchBox(pathname: string): boolean {
  return pathname === HOME_PATH || pathname === SEARCH_PATH;
}

export function TopBar({ email, taps }: TopBarProps) {
  const { pathname } = useLocation();
  return (
    <header className="topbar">
      {!hasOwnSearchBox(pathname) && <FrameSearch />}
      <AccountMenu key={pathname} email={email} taps={taps} />
    </header>
  );
}
