import { QueryClientProvider } from '@tanstack/react-query';
import type { QueryClient } from '@tanstack/react-query';
import { BrowserRouter } from 'react-router-dom';
import { AuthProvider } from '@shared/auth';
import type { AuthSource } from '@shared/auth';
import { SearchProvider } from '@features/search';
import type { SearchPorts } from '@features/search';
import { AppRoutes } from '@/web/view/AppRoutes';

interface AppProps {
  source: AuthSource;
  queries: QueryClient;
  searchPorts: SearchPorts;
}

export function App({ source, queries, searchPorts }: AppProps) {
  return (
    <AuthProvider source={source}>
      <QueryClientProvider client={queries}>
        <SearchProvider ports={searchPorts}>
          <BrowserRouter>
            <AppRoutes />
          </BrowserRouter>
        </SearchProvider>
      </QueryClientProvider>
    </AuthProvider>
  );
}
