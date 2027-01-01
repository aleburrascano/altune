import { portsWith, renderSearch } from '@features/search/__tests__/searchHarness';
import { fakeVisibility, hitOf, pageOf } from '@testing/searchFakes';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { act, fireEvent, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const PATH = '/search?q=first+light';
const HALF = 0.5;
const JUST_UNDER_HALF = 0.49;
const TRACK = hitOf({
  resultSignature: 'sig-1',
  confidence: 'high',
  sources: [{ provider: 'deezer', externalId: '100' }],
});
const ALBUM = hitOf({
  kind: 'album',
  title: 'Dawn',
  favoriteKey: 'fav-album',
  resultSignature: 'sig-2',
  confidence: 'low',
  sources: [{ provider: 'itunes', externalId: '200' }],
});

function page(searchId: string | null) {
  return pageOf({
    searchId,
    results: [TRACK, ALBUM],
    sections: [
      { kind: 'track', hasMore: false, items: [TRACK] },
      { kind: 'album', hasMore: false, items: [ALBUM] },
    ],
  });
}

describe('search impressions', () => {
  it('sends one results_shown with a row per result once half of a result is in view', async () => {
    const visibility = fakeVisibility();
    const { telemetry, events } = recordingTelemetry();
    renderSearch(
      portsWith(
        { search: () => Promise.resolve(page('search-1')) },
        { watchVisibility: visibility.watch },
      ),
      PATH,
      telemetry,
    );
    await screen.findByRole('heading', { name: 'Songs' });

    act(() => {
      visibility.reveal(HALF);
    });
    act(() => {
      visibility.reveal(HALF);
    });

    expect(events).toEqual([
      {
        type: 'results_shown',
        search_id: 'search-1',
        correlation_id: 'journey-1',
        payload: {
          results: [
            { result_signature: 'sig-1', position: 0, provider: 'deezer', confidence: 'high' },
            { result_signature: 'sig-2', position: 1, provider: 'itunes', confidence: 'low' },
          ],
        },
      },
    ]);
  });

  it('sends nothing while less than half of every result is in view', async () => {
    const visibility = fakeVisibility();
    const { telemetry, events } = recordingTelemetry();
    renderSearch(
      portsWith(
        { search: () => Promise.resolve(page('search-1')) },
        { watchVisibility: visibility.watch },
      ),
      PATH,
      telemetry,
    );
    await screen.findByRole('heading', { name: 'Songs' });

    act(() => {
      visibility.reveal(JUST_UNDER_HALF);
    });

    expect(events).toEqual([]);
  });

  it('watches only the search results, not the unreleased rows', async () => {
    const visibility = fakeVisibility();
    const { telemetry } = recordingTelemetry();
    renderSearch(
      portsWith(
        { search: () => Promise.resolve(page('search-1')) },
        { watchVisibility: visibility.watch },
      ),
      PATH,
      telemetry,
    );
    await screen.findByRole('heading', { name: 'Songs' });

    expect(visibility.observed().every((row) => row.matches('.sx-top, li.hit, li.sx-card'))).toBe(
      true,
    );
    expect(visibility.observed().length).toBeGreaterThan(0);
  });

  it('watches each row of a result list, found by its role', async () => {
    const visibility = fakeVisibility();
    const { telemetry } = recordingTelemetry();
    renderSearch(
      portsWith(
        { search: () => Promise.resolve(page('search-1')) },
        { watchVisibility: visibility.watch },
      ),
      PATH,
      telemetry,
    );

    const songs = await screen.findByRole('region', { name: 'Songs' });
    const rows = within(songs).getAllByRole('listitem');

    expect(rows.length).toBeGreaterThan(0);
    expect(rows.every((row) => visibility.observed().includes(row))).toBe(true);
  });

  it('sends nothing for a reply without a search id', async () => {
    const visibility = fakeVisibility();
    const { telemetry, events } = recordingTelemetry();
    renderSearch(
      portsWith(
        { search: () => Promise.resolve(page(null)) },
        { watchVisibility: visibility.watch },
      ),
      PATH,
      telemetry,
    );
    await screen.findByRole('heading', { name: 'Songs' });

    act(() => {
      visibility.reveal(1);
    });

    expect(events).toEqual([]);
  });

  it('keeps one watcher while the person types in the search box', async () => {
    const visibility = fakeVisibility();
    const { telemetry } = recordingTelemetry();
    renderSearch(
      portsWith(
        { search: () => Promise.resolve(page('search-1')) },
        { watchVisibility: visibility.watch },
      ),
      PATH,
      telemetry,
    );
    await screen.findByRole('heading', { name: 'Songs' });
    const madeOnShow = visibility.watchersMade();

    fireEvent.change(
      screen.getByRole('searchbox', { name: 'Search for songs, albums and artists' }),
      {
        target: { value: 'first ligh' },
      },
    );

    expect(madeOnShow).toBe(1);
    expect(visibility.watchersMade()).toBe(1);
  });

  it('watches the rows a kind filter shows', async () => {
    const visibility = fakeVisibility();
    const { telemetry } = recordingTelemetry();
    renderSearch(
      portsWith(
        { search: () => Promise.resolve(page('search-1')) },
        { watchVisibility: visibility.watch },
      ),
      PATH,
      telemetry,
    );
    await screen.findByRole('heading', { name: 'Songs' });

    fireEvent.click(screen.getByRole('button', { name: 'Albums' }));
    const card = await screen.findByRole('region', { name: 'Albums' });

    const shown = card.querySelectorAll('li.sx-card, li.hit');
    expect(shown.length).toBeGreaterThan(0);
    expect([...shown].every((row) => visibility.observed().includes(row))).toBe(true);
  });
});
