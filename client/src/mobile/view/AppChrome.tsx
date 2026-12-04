import type { ReactNode } from 'react';
import { useRouter, useSegments, usePathname } from 'expo-router';

import { TAB_ROUTES, type TabRoute } from '@shared/ui';

import { WideChrome } from '@/mobile/view/wideChrome';

function activeTabRouteFor(pathname: string): TabRoute {
  const match = TAB_ROUTES.find((route) => pathname.startsWith(`/${route}`));
  return match ?? 'discover';
}

function useOnChromeRoute(): boolean {
  const segments = useSegments();
  const first: string | undefined = segments[0];
  return first === '(tabs)' || first === 'player';
}

export interface AppChromeProps {
  isWideWeb: boolean;
  children: ReactNode;
}

function navigateToTab(router: ReturnType<typeof useRouter>) {
  return (route: TabRoute) => router.push(`/${route}`);
}

export function AppChrome({ isWideWeb, children }: AppChromeProps) {
  const pathname = usePathname();
  const router = useRouter();
  const onChromeRoute = useOnChromeRoute();
  if (!(isWideWeb && onChromeRoute)) return <>{children}</>;

  return (
    <WideChrome activeRoute={activeTabRouteFor(pathname)} onNavigate={navigateToTab(router)}>
      {children}
    </WideChrome>
  );
}
