import { render } from '@testing-library/react';
import type { ReactNode } from 'react';
import { TelemetryProvider } from '@shared/telemetry';
import type { Telemetry } from '@shared/telemetry';
import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom';
import { SearchProvider, SearchScreen } from '@features/search';
import type { SearchPage, SearchPort, SearchPorts } from '@features/search';
import { FakePlaylistSheet } from '@testing/playlistSheetFake';
import { fakeSearchPorts } from '@testing/searchFakes';

export type PageReply = SearchPage | Error;

interface ScriptedSearch {
  readonly search: SearchPort['search'];
  readonly queries: string[];
  readonly offsets: number[];
}

export function scriptedSearch(replies: readonly PageReply[]): ScriptedSearch {
  const queries: string[] = [];
  const offsets: number[] = [];
  return {
    queries,
    offsets,
    search: (request) => {
      const reply = replies[Math.min(queries.length, replies.length - 1)];
      queries.push(request.q);
      offsets.push(request.offset);
      if (reply === undefined || reply instanceof Error) {
        return Promise.reject(reply ?? new Error('nothing scripted'));
      }
      return Promise.resolve(reply);
    },
  };
}

export function portsWith(
  search: Partial<SearchPort>,
  others: Partial<SearchPorts> = {},
): SearchPorts {
  const base = fakeSearchPorts();
  return { ...base, ...others, search: { ...base.search, ...search } };
}

function LocationProbe() {
  const location = useLocation();
  return <p data-testid="location">{`${location.pathname}${location.search}`}</p>;
}

interface WrapperProps {
  children: ReactNode;
}

function wrapperOf(telemetry: Telemetry | undefined) {
  return function Wrapper({ children }: WrapperProps) {
    if (telemetry === undefined) return children;
    return <TelemetryProvider telemetry={telemetry}>{children}</TelemetryProvider>;
  };
}

export function renderSearch(ports: SearchPorts, path = '/search', telemetry?: Telemetry) {
  const queries = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={queries}>
      <SearchProvider ports={ports} playlistSheet={FakePlaylistSheet}>
        <MemoryRouter initialEntries={[path]}>
          <Routes>
            <Route
              path="/search"
              element={
                <>
                  <SearchScreen />
                  <LocationProbe />
                </>
              }
            />
            <Route path="*" element={<LocationProbe />} />
          </Routes>
        </MemoryRouter>
      </SearchProvider>
    </QueryClientProvider>,
    { wrapper: wrapperOf(telemetry) },
  );
  return userEvent.setup();
}
