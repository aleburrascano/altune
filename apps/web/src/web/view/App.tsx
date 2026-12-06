import { BrowserRouter } from 'react-router-dom';
import { AuthProvider } from '@shared/auth';
import type { AuthSource } from '@shared/auth';
import { AppRoutes } from '@/web/view/AppRoutes';

interface AppProps {
  source: AuthSource;
}

export function App({ source }: AppProps) {
  return (
    <AuthProvider source={source}>
      <BrowserRouter>
        <AppRoutes />
      </BrowserRouter>
    </AuthProvider>
  );
}
