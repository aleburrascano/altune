import { Navigate, Route, Routes } from 'react-router-dom';
import { SignInScreen } from '@features/account';
import {
  AlbumScreen,
  ArtistScreen,
  SEARCH_PATH,
  SEARCH_ROUTE_PATTERNS,
  SearchScreen,
  TrackScreen,
} from '@features/search';
import {
  AlbumLibraryScreen,
  ArtistLibraryScreen,
  LIBRARY_PATH,
  LIBRARY_ROUTE_PATTERNS,
  LibraryScreen,
  PlaylistScreen,
} from '@features/library';
import { useSession } from '@shared/auth';
import { AppFrame } from '@/web/view/AppFrame';
import { HomeScreen } from '@/web/view/HomeScreen';
import { NotFoundScreen } from '@/web/view/NotFoundScreen';
import { Splash } from '@/web/view/Splash';

export function AppRoutes() {
  const session = useSession();
  if (session.status === 'loading') return <Splash />;
  const signInPage =
    session.status === 'signed-in' ? <Navigate to="/" replace /> : <SignInScreen />;
  const frame =
    session.status === 'signed-in' ? (
      <AppFrame email={session.session.user.email} />
    ) : (
      <Navigate to="/sign-in" replace />
    );
  return (
    <Routes>
      <Route path="/sign-in" element={signInPage} />
      <Route element={frame}>
        <Route index element={<HomeScreen />} />
        <Route path={SEARCH_PATH} element={<SearchScreen />} />
        <Route path={SEARCH_ROUTE_PATTERNS.track} element={<TrackScreen />} />
        <Route path={SEARCH_ROUTE_PATTERNS.album} element={<AlbumScreen />} />
        <Route path={SEARCH_ROUTE_PATTERNS.artist} element={<ArtistScreen />} />
        <Route path={LIBRARY_PATH} element={<LibraryScreen />} />
        <Route path={LIBRARY_ROUTE_PATTERNS.album} element={<AlbumLibraryScreen />} />
        <Route path={LIBRARY_ROUTE_PATTERNS.artist} element={<ArtistLibraryScreen />} />
        <Route path={LIBRARY_ROUTE_PATTERNS.playlist} element={<PlaylistScreen />} />
        <Route path="*" element={<NotFoundScreen />} />
      </Route>
    </Routes>
  );
}
