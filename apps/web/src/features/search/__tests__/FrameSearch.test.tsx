import type { SearchPorts } from '@features/search';
import { FrameSearch, SearchProvider } from '@features/search';
import { portsWith } from '@features/search/__tests__/searchHarness';
import type { Telemetry } from '@shared/telemetry';
import { TelemetryProvider } from '@shared/telemetry';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { expectAccessible } from '@testing/axe';
import { FakePlaylistSheet } from '@testing/playlistSheetFake';
import { recordingTelemetry, typesOf } from '@testing/telemetryFakes';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom';
import { describe, expect, it } from 'vitest';

function Where() {
  const location = useLocation();
  return <p data-testid="where">{`${location.pathname}${location.search}`}</p>;
}

function renderFrameSearch(ports: SearchPorts, telemetry: Telemetry) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  const view = render(
    <TelemetryProvider telemetry={telemetry}>
      <QueryClientProvider client={client}>
        <SearchProvider ports={ports} playlistSheet={FakePlaylistSheet}>
          <MemoryRouter initialEntries={['/library']}>
            <FrameSearch />
            <Routes>
              <Route path="*" element={<Where />} />
            </Routes>
          </MemoryRouter>
        </SearchProvider>
      </QueryClientProvider>
    </TelemetryProvider>,
  );
  return { user: userEvent.setup(), container: view.container };
}

function recordingHistory(saved: string[]): SearchPorts {
  return portsWith({
    recordHistory: (query) => {
      saved.push(query);
      return Promise.resolve();
    },
  });
}

describe('the search field of the top bar', () => {
  it('opens the results for the tidied query, records it and starts a search_submitted', async () => {
    const recorded = recordingTelemetry();
    const saved: string[] = [];
    const { user } = renderFrameSearch(recordingHistory(saved), recorded.telemetry);

    await user.type(screen.getByRole('searchbox'), '  in   rainbows {Enter}');

    expect(screen.getByTestId('where')).toHaveTextContent('/search?q=in+rainbows');
    await waitFor(() => {
      expect(saved).toEqual(['in rainbows']);
    });
    expect(typesOf(recorded.events)).toEqual(['search_submitted']);
  });

  it('says a query is too short, and goes nowhere and records nothing', async () => {
    const recorded = recordingTelemetry();
    const saved: string[] = [];
    const { user } = renderFrameSearch(recordingHistory(saved), recorded.telemetry);

    await user.type(screen.getByRole('searchbox'), 'a{Enter}');

    expect(screen.getByRole('status')).toHaveTextContent('Type at least 2 characters to search.');
    expect(screen.getByRole('searchbox')).toHaveAccessibleDescription(
      'Type at least 2 characters to search.',
    );
    expect(screen.getByTestId('where')).toHaveTextContent('/library');
    expect(saved).toEqual([]);
    expect(typesOf(recorded.events)).toEqual([]);
  });

  it('sends nothing for spaces alone, with no hint', async () => {
    const recorded = recordingTelemetry();
    const saved: string[] = [];
    const { user } = renderFrameSearch(recordingHistory(saved), recorded.telemetry);

    await user.type(screen.getByRole('searchbox'), '   {Enter}');

    expect(screen.queryByRole('status')).not.toBeInTheDocument();
    expect(screen.getByTestId('where')).toHaveTextContent('/library');
    expect(saved).toEqual([]);
  });

  it('is accessible, with the field named', async () => {
    const { container } = renderFrameSearch(portsWith({}), recordingTelemetry().telemetry);

    expect(
      screen.getByRole('searchbox', { name: 'Search for songs, albums and artists' }),
    ).toBeVisible();
    await expectAccessible(container);
  });
});
