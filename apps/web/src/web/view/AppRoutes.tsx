import { Navigate, Route, Routes } from 'react-router-dom';
import { SignInScreen } from '@features/account';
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
        <Route path="*" element={<NotFoundScreen />} />
      </Route>
    </Routes>
  );
}
