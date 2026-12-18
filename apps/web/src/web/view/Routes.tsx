import {
  ACCOUNT_PATH,
  AuthLinkScreen,
  ForgotPasswordScreen,
  ResetPasswordScreen,
  SignInScreen,
  SignOutButton,
  SignUpScreen,
} from '@features/account';
import {
  AlbumLibraryScreen,
  ArtistLibraryScreen,
  FeaturingScreen,
  LIBRARY_PATH,
  LIBRARY_ROUTE_PATTERNS,
  LibraryScreen,
  PlaylistScreen,
} from '@features/library';
import {
  AlbumScreen,
  ArtistScreen,
  FAVORITES_PATH,
  FavoritesScreen,
  SEARCH_ROUTE_PATTERNS,
  SearchScreen,
  TopMatchButton,
  TrackScreen,
  UnreleasedScreen,
} from '@features/search';
import { SETTINGS_PATH, SettingsScreen } from '@features/settings';
import type { SessionState } from '@shared/auth';
import { AUTH_LANDING_PATH, useSession } from '@shared/auth';
import { SEARCH_PATH } from '@shared/routes';
import type { ReactNode } from 'react';
import { useEffect } from 'react';
import { Navigate, Route, Routes } from 'react-router-dom';
import { AppFrame } from '@/web/view/AppFrame';
import { HomeScreen } from '@/web/view/HomeScreen';
import { useLaunchSignals } from '@/web/view/LifecycleContext';
import { NotFoundScreen } from '@/web/view/NotFoundScreen';
import { Splash } from '@/web/view/Splash';

function signedOutOnly(status: SessionState['status'], page: ReactNode): ReactNode {
  return status === 'signed-in' ? <Navigate to="/" replace /> : page;
}

export function AppRoutes() {
  const session = useSession();
  const { usable } = useLaunchSignals();
  const resolved = session.status !== 'loading';
  useEffect(() => {
    if (resolved) usable();
  }, [resolved, usable]);
  if (!resolved) return <Splash />;
  const frame =
    session.status === 'signed-in' ? (
      <AppFrame email={session.session.user.email} />
    ) : (
      <Navigate to="/sign-in" replace />
    );
  const settingsPage =
    session.status === 'signed-in' ? (
      <SettingsScreen
        email={session.session.user.email}
        signOut={(confirmed) => <SignOutButton onConfirmed={confirmed} />}
      />
    ) : null;
  const resetPage =
    session.status === 'signed-in' ? (
      <ResetPasswordScreen />
    ) : (
      <Navigate to={ACCOUNT_PATH.signIn} replace />
    );
  return (
    <Routes>
      <Route path={ACCOUNT_PATH.signIn} element={signedOutOnly(session.status, <SignInScreen />)} />
      <Route path={ACCOUNT_PATH.signUp} element={signedOutOnly(session.status, <SignUpScreen />)} />
      <Route
        path={ACCOUNT_PATH.forgotPassword}
        element={signedOutOnly(session.status, <ForgotPasswordScreen />)}
      />
      <Route path={ACCOUNT_PATH.resetPassword} element={resetPage} />
      <Route path={AUTH_LANDING_PATH.callback} element={<AuthLinkScreen kind="oauth" />} />
      <Route path={AUTH_LANDING_PATH.confirm} element={<AuthLinkScreen kind="confirm" />} />
      <Route path={AUTH_LANDING_PATH.recovery} element={<AuthLinkScreen kind="recovery" />} />
      <Route element={frame}>
        <Route index element={<HomeScreen />} />
        <Route path={SEARCH_PATH} element={<SearchScreen />} />
        <Route path={SEARCH_ROUTE_PATTERNS.track} element={<TrackScreen />} />
        <Route path={SEARCH_ROUTE_PATTERNS.album} element={<AlbumScreen />} />
        <Route path={SEARCH_ROUTE_PATTERNS.artist} element={<ArtistScreen />} />
        <Route path={SEARCH_ROUTE_PATTERNS.artistUnreleased} element={<UnreleasedScreen />} />
        <Route path={LIBRARY_PATH} element={<LibraryScreen />} />
        <Route path={LIBRARY_ROUTE_PATTERNS.album} element={<AlbumLibraryScreen />} />
        <Route path={LIBRARY_ROUTE_PATTERNS.artist} element={<ArtistLibraryScreen />} />
        <Route
          path={LIBRARY_ROUTE_PATTERNS.featuring}
          element={<FeaturingScreen explore={(name) => <TopMatchButton name={name} />} />}
        />
        <Route path={LIBRARY_ROUTE_PATTERNS.playlist} element={<PlaylistScreen />} />
        <Route path={FAVORITES_PATH} element={<FavoritesScreen />} />
        <Route path={SETTINGS_PATH} element={settingsPage} />
        <Route path="*" element={<NotFoundScreen />} />
      </Route>
    </Routes>
  );
}
